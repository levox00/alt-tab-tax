//! Opt-in snapshots live only inside one stdio session. No timer thread
//! exists until the first retained result, or after the last expires.
use super::{Result, nonce, output::MAX};
use serde::Deserialize;
use serde_json::{Value, json};
use std::{
    collections::VecDeque,
    sync::{Arc, Mutex},
    thread,
    time::{Duration, Instant},
};

const TTL: Duration = Duration::from_secs(600);

#[derive(Clone)]
pub struct Snapshot {
    pub command: Arc<CommandKey>,
    pub stdout: Arc<str>,
    pub stderr: Arc<str>,
}
#[derive(PartialEq)]
pub struct CommandKey(pub String, pub Vec<String>, pub String);

type Items = VecDeque<(Instant, String, Snapshot)>;
#[derive(Default)]
pub struct History(Arc<Mutex<Items>>);

#[derive(Deserialize)]
#[serde(deny_unknown_fields)]
struct Page {
    output_id: String,
    stream: String,
    #[serde(default)]
    offset: usize,
    #[serde(default)]
    limit: usize,
}

fn expire(items: &mut Items) {
    while items.front().is_some_and(|(t, _, _)| t.elapsed() >= TTL) {
        items.pop_front();
    }
}

impl History {
    pub fn put(&self, value: Snapshot) -> Result<String> {
        let id = nonce()?;
        let mut items = self.0.lock().unwrap();
        if items.is_empty() {
            let weak = Arc::downgrade(&self.0);
            thread::Builder::new()
                .name("log expiry".into())
                .spawn(move || {
                    while let Some(store) = weak.upgrade() {
                        let delay = {
                            let mut items = store.lock().unwrap();
                            expire(&mut items);
                            let Some((then, _, _)) = items.front() else {
                                return;
                            };
                            TTL.saturating_sub(then.elapsed())
                        };
                        drop(store);
                        thread::sleep(delay);
                    }
                })?;
        }
        if items.len() == 4 {
            items.pop_front();
        }
        items.push_back((Instant::now(), id.clone(), value));
        Ok(id)
    }

    pub fn get(&self, id: &str) -> Result<Snapshot> {
        let items = self.0.lock().unwrap();
        items
            .iter()
            .find(|(t, k, _)| k == id && t.elapsed() < TTL)
            .map(|(_, _, v)| v.clone())
            .ok_or_else(|| {
                "output_id unavailable in this session (expired, evicted or unknown)".into()
            })
    }

    pub fn read(&self, args: Value) -> Result<Value> {
        let Page {
            output_id,
            stream,
            offset,
            limit,
        } = serde_json::from_value(args)?;
        let value = self.get(&output_id)?;
        let s = match stream.as_str() {
            "stdout" => value.stdout,
            "stderr" => value.stderr,
            _ => return Err("select stdout or stderr".into()),
        };
        let limit = if limit == 0 { 4096 } else { limit };
        if !(4..=MAX).contains(&limit) || !s.is_char_boundary(offset) {
            return Err("invalid size or UTF-8 byte offset".into());
        }
        let end = s.floor_char_boundary((offset + limit).min(s.len()));
        Ok(json!({"text":s[offset..end],"next_offset":end,"eof":end==s.len()}))
    }
}
#[cfg(test)]
mod tests {
    use super::*;
    #[test]
    fn scoped_bounded_pages() {
        let h = History::default();
        let data = Snapshot {
            command: Arc::new(CommandKey("a".into(), vec![], String::new())),
            stdout: "a🎮b".into(),
            stderr: "".into(),
        };
        let id = h.put(data.clone()).unwrap();
        assert!(History::default().get(&id).is_err());
        assert_eq!(
            h.read(json!({"output_id":id,"stream":"stdout","limit":4}))
                .unwrap()["text"],
            "a"
        );
        assert!(
            h.read(json!({"output_id":id,"stream":"stdout","offset":2}))
                .is_err()
        );
        for _ in 0..4 {
            h.put(data.clone()).unwrap();
        }
        assert!(h.get(&id).is_err());
    }
}
