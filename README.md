# Mod Config Cleaner

Herramienta gratuita para instancias modeadas de Minecraft (Forge,
NeoForge, Fabric y Quilt). Encuentra los archivos de configuración que
quedaron **huérfanos** — es decir, que pertenecen a un mod que ya
desinstalaste — y los saca de en medio sin arriesgarse a romper nada.

## El problema que resuelve

Cuando vas probando y sacando mods de una instancia con el tiempo,
la carpeta `config/` se va llenando de archivos de mods que ya no
están. Eso no rompe nada por sí solo, pero en algunos casos sí genera
crasheos raros. La solución "fácil" es borrar toda la carpeta `config/`,
pero ahí perdés también la configuración de los mods que **sí** seguís
usando, y todo vuelve a sus valores por defecto.

Esta herramienta hace el trabajo intermedio: revisa qué mods tenés
realmente instalados y compara contra lo que hay en `config/`, para que
solo se toque lo que sobra.

## Qué hace (y qué no)

- Lee tu carpeta `mods/` y averigua qué mods están activos de verdad
  (abre cada `.jar` y lee su información interna, no adivina por el
  nombre del archivo).
- Revisa tu carpeta `config/` y clasifica cada archivo o carpeta en:
  - **OK** — corresponde a un mod que seguís teniendo instalado.
  - **HUÉRFANA** — ningún mod instalado lo reclama.
  - **INCIERTA** — hay dudas (el nombre se parece a más de un mod
    activo), así que no se toca y queda para que la revises vos.
- Te muestra un resumen y **pregunta antes de mover nada**.
- Si confirmás, **mueve** (nunca borra) las huérfanas a una carpeta
  aparte, con fecha y hora, junto con un reporte de texto de todo lo
  que pasó en esa corrida.

Si algo se rompe después de correrlo, los archivos movidos siguen
ahí — se copian de vuelta a `config/` a mano y quedan como antes.

## Cómo se usa

1. Descargá `modconfigcleaner.exe` (ver más abajo).
2. Copialo a la carpeta raíz de tu instancia — la que tiene `mods/` y
   `config/` adentro, como hermanas.
3. Hacé doble clic.
4. Leé el resumen que aparece en la ventana. Te va a preguntar algo
   así:

   ```
   ¿Mover 3 configs huérfanas a ...\_config_backups\<fecha>\? [s/N]:
   ```

   - Escribí **s** y Enter para moverlas.
   - Escribí **n** (o solo Enter) para no tocar nada — sirve para mirar
     el reporte primero sin arriesgar nada.
5. Al final apretás Enter para cerrar la ventana.

**Recomendación:** la primera vez que lo corras en una instancia,
respondé que no y leé bien el reporte, sobre todo la sección
INCIERTAS. Una vez que confíes en cómo clasifica tu instancia, ya
podés confirmar los movimientos sin drama.

### Si el tool no encuentra tu instancia

Si al abrirlo te dice que no encuentra `mods` y `config`, es porque el
`.exe` no está en el lugar correcto — tiene que estar **en la misma
carpeta** que esas dos, no adentro de ninguna de las dos ni en la
carpeta de arriba.

### Ajustar qué se considera "en uso"

Al lado del `.exe` se crea (o se puede editar a mano) un archivo
llamado `mcc_allowlist.txt`. Ahí se pueden agregar nombres de config
que siempre hay que dejar tranquilos (por ejemplo, configuración
compartida entre varios mods que el tool no puede atar a uno solo).
El archivo trae comentarios explicando el formato.

## Descarga

Bajá la última versión desde la sección
[Releases](https://github.com/chomusuke-png/mod-config-cleaner/releases)
del repositorio.

> Al ser un `.exe` sin firma digital, es posible que Windows
> (SmartScreen) o el antivirus muestren una advertencia la primera vez
> que lo abrís. Es un falso positivo típico de programas nuevos y sin
> firmar — el código es público en este mismo repositorio si querés
> revisarlo antes de confiar en él.

## Cosas a tener en cuenta

- Un mod **deshabilitado** (`.jar.disabled`) no protege su config: se
  trata igual que si el mod no estuviera.
- El tool nunca borra nada por su cuenta — siempre mueve a
  `_config_backups/<fecha>/`, dentro de la misma instancia.
- El matching es un heurístico, no magia: puede haber casos raros mal
  clasificados. Por eso existe la categoría INCIERTA y por eso conviene
  revisar el reporte antes de confirmar, sobre todo las primeras veces.

## Licencia

MIT — ver [LICENSE](LICENSE).
