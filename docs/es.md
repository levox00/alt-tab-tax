# Alt-Tab Tax

[English](../README.md) · [Deutsch](de.md) · [简体中文](zh-CN.md) · [日本語](ja.md) · [한국어](ko.md) · **Español** · [Português (Brasil)](pt-BR.md) · [Français](fr.md)

**Tú juegas el duelo. Tu agente compila. PowerShell se queda en el banquillo.**

`taxfree` ejecuta comandos en segundo plano en Windows, macOS y Linux. Devuelve la salida y el código de salida al programa que lo invoca. Un único ejecutable incluye la interfaz de línea de comandos y el servidor MCP local.

[Descargas](https://github.com/levox00/alt-tab-tax/releases/latest) · [Reglas del agente](../AGENTS.md) · [Detalles técnicos y pruebas (en inglés)](../README.md)

Desde la **versión 0.4.0**, la CLI y el servidor MCP están escritos en Rust. Los paquetes precompilados no requieren instalar Rust. Para actualizar, extrae el archivo verificado en otra carpeta, cambia la ruta del ejecutable en la configuración MCP existente y reinicia el cliente. Comprueba la ruta y la versión con `taxfree_status`.

## Instalación

Copia el mensaje en tu agente. Elige el ámbito y el modo en una sola respuesta.

```text
Configura Alt-Tab Tax. Haz ambas preguntas en un solo mensaje y espera las dos respuestas.
¿Dónde quieres activarlo?
1. En todos mis proyectos de este cliente
2. Solo en el proyecto actual, desde su directorio raíz
3. En una carpeta concreta. Pregúntame la ruta y si quiero incluir
   los repositorios anidados.

¿Qué modo prefieres?
- Auto (recomendado) usa Taxfree MCP directamente. Solo si MCP falta desde el principio
  y las reglas lo permiten, se puede usar el lanzador de confianza de Taxfree.
- Estricto exige Taxfree MCP. Si falta, detente e informa sin usar otra vía.
En ambos modos corrige los fallos normales de las pruebas autorizadas y repítelas
con aislamiento sin volver a preguntar. Detente si falla el inicio o el aislamiento.
Aplica lo mismo a los subagentes. Usa setup.mjs con --mode auto o --mode strict
según mi elección o integra las reglas a mano. Conserva las reglas más estrictas.

Hasta que responda, no uses herramientas, descargues archivos ni hagas cambios.
Después sigue la guía de instalación manual de esta página.
https://github.com/levox00/alt-tab-tax#install
Descarga el paquete para mi sistema y CPU. Verifica la suma de comprobación
antes de extraerlo. Configura el servidor MCP taxfree e integra las reglas
de protección del foco solo en el ámbito elegido. Respeta los ajustes, permisos
y reglas existentes. Evita duplicados. Si el cliente no admite ese ámbito
exacto, consúltame antes de hacer cambios. Indica qué rutas has modificado
y prueba run_quiet con focus-ok en el ámbito elegido. Si primero hay que
reiniciar el cliente, explícame cómo completar la prueba.
```

<details>
<summary><strong>🛠️ Instalación manual · Descargas, ámbito, configuración de MCP y prueba</strong></summary>

### 1. Elige tu versión

| Sistema | Descarga | Cómo protege el foco |
| --- | --- | --- |
| Windows 10/11 | [x64 ZIP](https://github.com/levox00/alt-tab-tax/releases/latest/download/alt-tab-tax-windows-x64.zip) | Un escritorio Win32 oculto y un objeto de trabajo por ejecución |
| macOS | [Apple Silicon](https://github.com/levox00/alt-tab-tax/releases/latest/download/alt-tab-tax-macos-arm64.tar.gz) · [Intel](https://github.com/levox00/alt-tab-tax/releases/latest/download/alt-tab-tax-macos-x64.tar.gz) | Una sesión de procesos independiente y un perfil que limita el acceso a WindowServer y Launch Services y bloquea `open` y `osascript` |
| Linux | [x64](https://github.com/levox00/alt-tab-tax/releases/latest/download/alt-tab-tax-linux-x64.tar.gz) · [ARM64](https://github.com/levox00/alt-tab-tax/releases/latest/download/alt-tab-tax-linux-arm64.tar.gz) | Sesión independiente y directorio de ejecución privado. El proceso no hereda las direcciones de X11, Wayland ni del bus D-Bus de la sesión |

En macOS y Linux, usa herramientas de línea de comandos o modos sin interfaz gráfica. No se crea un segundo escritorio gráfico. macOS requiere [sandbox-exec](https://man.freebsd.org/cgi/man.cgi?query=sandbox-exec&sektion=1&manpath=macOS+26.7), una utilidad obsoleta. Si el sistema rechaza el perfil, se cancela la ejecución. Los binarios se distribuyen sin firma del editor y las versiones de macOS no están notarizadas por Apple. También puedes [compilar desde el código fuente](../README.md#build-and-test).

Descarga [SHA256SUMS.txt](https://github.com/levox00/alt-tab-tax/releases/latest/download/SHA256SUMS.txt) de la misma versión. Antes de extraer el paquete, compara su hash con el de la entrada que coincida exactamente con el nombre del archivo. Si los valores difieren, detén la instalación.

- **Windows** — PowerShell · `Get-FileHash .\alt-tab-tax-windows-x64.zip -Algorithm SHA256` Extrae el ZIP en una ruta fija como `C:\Tools\AltTabTax`.
- **macOS** — `shasum -a 256 alt-tab-tax-macos-arm64.tar.gz` (en Intel, cambia arm64 por x64).
- **Linux** — `sha256sum alt-tab-tax-linux-x64.tar.gz` (en ARM64, cambia x64 por arm64).

En macOS y Linux, abre la carpeta donde extrajiste el paquete y ejecuta estos comandos.

```sh
mkdir -p "$HOME/.local/bin"
install -m 755 taxfree "$HOME/.local/bin/taxfree"
```

### 2. Elige dónde activarlo

Puedes compartir el ejecutable entre varios proyectos. En [Codex](https://developers.openai.com/codex/mcp/), elige una fila y usa los dos archivos que indica.

| Ámbito | Reglas del agente | Configuración de MCP |
| --- | --- | --- |
| Todos tus proyectos | `~/.codex/AGENTS.md` | `~/.codex/config.toml` |
| Solo el proyecto actual | `<proyecto>/AGENTS.md` | `<proyecto>/.codex/config.toml` |
| Una carpeta concreta | `<carpeta>/AGENTS.md` | `<carpeta>/.codex/config.toml` |

Si definiste `CODEX_HOME`, usa esa ruta en lugar de `~/.codex`. Codex solo carga la configuración local de proyectos de confianza. Inicia la sesión en la carpeta elegida. Los repositorios Git anidados pueden tener su propia raíz y omitir los archivos superiores. Configura por separado los que quieras incluir. Antes de limitar el ámbito, revisa las reglas globales existentes.

### 3. Conecta tu agente

Incorpora las reglas de [AGENTS.md](../AGENTS.md) de este repositorio al archivo de instrucciones elegido. Si en esa ubicación tiene prioridad [`AGENTS.override.md`](https://developers.openai.com/codex/guides/agents-md/), edita ese archivo. Conserva las instrucciones y los permisos existentes.

Añade la siguiente sección una sola vez o actualízala si ya existe. Asigna a `command` la ruta absoluta del ejecutable (por ejemplo, `/Users/alex/.local/bin/taxfree`, `/home/alex/.local/bin/taxfree`). En otros clientes MCP, configura un servidor stdio local con el mismo ejecutable y argumento en el ámbito elegido.

```toml
[mcp_servers.taxfree]
command = 'C:\Tools\AltTabTax\taxfree.exe'
args = ["--mcp"]
tool_timeout_sec = 620
```

### 4. Prueba la conexión

Abre una sesión nueva en la carpeta elegida y pide al agente que invoque **taxfree → run_quiet** con los argumentos de tu sistema. Comprueba que devuelve `exit_code: 0` y que la salida estándar contiene `focus-ok`. Revisa el registro de herramientas para confirmar que la llamada es directa. Si se abre antes una terminal, puede robarte el foco.

**macOS / Linux**

```json
{"program":"/bin/echo","args":["focus-ok"],"timeout_ms":5000}
```

**Windows**

```json
{"program":"cmd.exe","args":["/d","/s","/c","echo focus-ok"],"timeout_ms":5000}
```

</details>

## Smart Output

En MCP, `run_quiet` agrupa líneas repetitivas de compilaciones y pruebas conocidas. Comprueba `exit_code` y `truncated`. Para código, JSON y diferencias, usa `output_mode: "raw"`. La CLI conserva la salida original.

Activa `retain_output: true` para consultar registros sin datos sensibles mediante `read_output`. Se guardan en memoria hasta cuatro ejecuciones durante diez minutos como máximo, con 4 MiB por flujo. `delta_from` compara ejecuciones del mismo comando. `--check-quiet` verifica el aislamiento sin abrir ventanas.

[Smart Output](../README.md#smart-output) · [Setup](../README.md#install) · [Skill](../skills/alt-tab-tax/SKILL.md)

## Comprueba el foco

En Windows, fuera de una partida, ejecuta `.\taxfree.exe --check 2>&1 | Out-String` en una ventana de PowerShell ya abierta. La ventana de prueba intentará tomar el foco 12 veces. No cambies de ventana durante la prueba. El resultado esperado es `foreground_changes=0`. En macOS y Linux, `taxfree --check` comprueba el entorno de ejecución sin medir los cambios de foco.

El agente debe iniciar taxfree directamente. Cuando termina el proceso principal o se agota el tiempo, taxfree cierra los procesos del trabajo en Windows y los del grupo original en macOS y Linux. Los procesos Unix que hayan abandonado el grupo pueden seguir activos. El límite predeterminado es de 10 minutos.

## Límites

Las reglas en Markdown orientan al agente sin bloquear el foco en todo el sistema. Un navegador abierto, otros servicios, los diálogos del sistema y las herramientas que omiten taxfree todavía pueden interrumpirte. Usa modos en segundo plano y perfiles de navegador independientes. Evita los programas que requieran interacción o permisos de administrador.

El servidor MCP local puede ejecutar cualquier programa con los permisos de tu cuenta. Conecta solo clientes de confianza y mantén activas las comprobaciones de permisos.
