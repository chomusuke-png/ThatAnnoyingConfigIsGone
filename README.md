# That Annoying Config Is Gone

Es una herramienta de consola para modpacks de Minecraft (Forge, NeoForge,
Fabric, Quilt) su objetivo es encontrar los configs huérfanos — los que quedaron
de un mod que ya se sacó — y los quita de `config/` sin arriesgarse a
romper nada.

## El problema

Vas probando mods, sacas algunos, y `config/` se te llena de archivos
de mods que ya no están. Usualmente no suele pasar nada, pero a veces tira crasheos
que a más de uno le ha dejado con dolor de cabeza. La solución de fuerza bruta es borrar toda la carpeta
`config/`, pero ahí se pierde también la config de los mods que se siguen
usando y todo vuelve a default.

Este tool hace el paso de en medio: mira qué mods tienes instalados de
verdad y compara contra lo que hay en `config/`, para tocar solo lo que
sobra.

## Qué hace

- Abre cada `.jar` de `mods/` (y las librerías que trae adentro) y lee
  su metadata real para saber qué mods están activos.
- Si un config no se llama como su mod, busca en el código de los mods
  instalados cuál lo usa. Así `etf_warnings.json` no se pierde solo
  porque el mod se llame distinto.
- Recorre `config/` y clasifica cada archivo/carpeta en:
  - **OK** — el mod sigue instalado.
  - **HUÉRFANA** — nadie lo reclama.
  - **INCIERTA** — hay indicios de que algún mod la usa, pero no
    certeza. No se toca, queda para que la revises tú.
- Muestra el resumen y pregunta antes de mover cualquier cosa.
- Si dices que sí, mueve (no borra) las huérfanas a una carpeta aparte
  con fecha, más un `report.txt` con el detalle de esa corrida.

Si algo se rompe después, los archivos siguen ahí — los copias de
vuelta a `config/` y quedan como antes.

## Cómo se usa

1. Descarga `ThatAnnoyingConfigIsGone_windows_amd64.exe` (Releases, más abajo).
2. Ponlo en la raíz de tu instancia, donde están `mods/` y `config/`
   como hermanas.
3. Doble clic.
4. Va a preguntar algo tipo:

   ```
   ¿Mover 3 configs huérfanas a ...\_config_backups\<fecha>\? [s/N]:
   ```

   - **s** + Enter → las mueve.
   - **n** (o Enter directo) → no toca nada, solo querías ver el reporte.
5. Enter para cerrar.

La primera vez en una instancia nueva, mejor decir que no y leer el
reporte con calma, sobre todo la parte de INCIERTAS. Una vez que le
agarras la confianza, ya vas confirmando al tiro.

### Si no encuentra tu instancia

El `.exe` tiene que estar en la misma carpeta que `mods/` y `config/`,
no adentro de ninguna ni un nivel arriba.

### Ajustar qué cuenta como "en uso"

Al lado del `.exe` se genera `mcc_allowlist.txt`. Ahí metes nombres de
config que siempre hay que dejar en paz — típicamente configs
compartidos entre varios mods que el tool no puede atar a uno solo. El
archivo trae el formato explicado adentro.

## Uso automático (pre-launch hooks)

Para no tener que correrlo a mano cada vez, se puede meter como
pre-launch command del launcher — corre antes de que abra Minecraft.
Dos flags para esto:

- `--path <carpeta>` — la instancia a usar, en vez de la carpeta actual.
- `--yes` — mueve las huérfanas sin preguntar y sin el "Presiona Enter"
  del final (no hay nadie ahí para apretarlo).

Ojo: `--yes` no pregunta nada por consola. Las INCIERTAS tampoco se
mueven, pero no porque haya una pregunta de por medio: el programa
**nunca las toca**, con `--yes` o sin él. Quedan en `config/`,
listadas en el reporte, hasta que las revises tú a mano.

En **Prism Launcher**: Editar instancia → Settings → Custom Commands →
Pre-launch command:

```
"C:\ruta\a\ThatAnnoyingConfigIsGone_windows_amd64.exe" --path "$INST_MC_DIR" --yes
```

`$INST_MC_DIR` es la carpeta de Minecraft de esa instancia (la que
tiene `mods/` y `config/` adentro). Ojo: hay un bug conocido de Prism
donde esa variable no escapa bien si la ruta tiene espacios — pruébalo
antes de confiar en que corre en cada partida.

En **Modrinth App**: Settings de la instancia → **Launch Hooks** →
Pre-launch:

```
"C:\ruta\a\ThatAnnoyingConfigIsGone_windows_amd64.exe" --path "C:\ruta\completa\a\la\instancia" --yes
```

Modrinth no tiene una variable como `$INST_MC_DIR` para la ruta de la
instancia, así que hay que poner la ruta completa a mano (la sacas
desde la carpeta de la instancia en el explorador de archivos). Ojo
con esto: **si el comando termina con código de salida distinto de 0,
Modrinth cancela el lanzamiento del juego** — no lo abre. Con `--yes`
eso solo pasa si hay un error real (instancia no encontrada, no se
pudo leer `mods/`, etc.), pero conviene saberlo antes de que un día el
juego no abra y no entiendas por qué.

**CurseForge App:** no tiene pre-launch hooks. Lo único configurable
es "Additional Arguments" en Configuración → Minecraft → Java Settings,
y eso son argumentos de la JVM, no un lugar para correr un programa
externo antes de lanzar. Si usas CurseForge, te queda correr el `.exe`
a mano (modo normal, sin flags) antes de abrir el juego.

**Recomendación:** antes de automatizarlo, corre el tool a mano un par
de veces sin `--yes` en esa instancia hasta que confíes en el reporte
y tengas la allowlist afinada. Meterlo en automático de entrada es la
forma de que un día mueva algo que no querías y no te enteres hasta
que se te resetea un mod.

## Descarga

[Releases](https://github.com/chomusuke-png/ThatAnnoyingConfigIsGone/releases)
del repo.

> Al no estar firmado el `.exe`, Windows (SmartScreen) o el antivirus
> pueden tirar una advertencia la primera vez. Es lo normal con
> programas nuevos sin firmar — el código está todo acá si quieres
> revisarlo antes de correrlo.

## A tener en cuenta

- Un mod deshabilitado (`.jar.disabled`) no salva su config: cuenta
  como si el mod no estuviera.
- Nunca borra nada solo, siempre mueve a `_config_backups/<fecha>/`
  dentro de la misma instancia.
- Si `mods/` está vacía o hay un jar que no se puede leer, nada se marca
  como huérfano: sin ver todos los mods no hay cómo estar seguro.
- El matching es un heurístico, no es infalible — por eso existe la
  categoría INCIERTA y por eso conviene mirar el reporte antes de
  confirmar, sobre todo las primeras veces.

## Licencia

MIT — ver [LICENSE](LICENSE).
