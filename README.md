# Mod Config Cleaner

Herramienta para instancias modeadas de Minecraft (Forge, NeoForge,
Fabric, Quilt) que encuentra los configs huérfanos — los que quedaron
de un mod que ya sacaste — y los saca de `config/` sin arriesgarse a
romper nada.

## El problema

Vas probando mods, sacás algunos, y `config/` se te llena de archivos
de mods que ya no están. A veces no pasa nada, a veces te tira crasheos
rarísimos. La solución de fuerza bruta es borrar toda la carpeta
`config/`, pero ahí perdés también la config de los mods que seguís
usando y todo vuelve a default.

Este tool hace el paso de en medio: mira qué mods tenés instalados de
verdad y compara contra lo que hay en `config/`, para tocar solo lo que
sobra.

## Qué hace

- Abre cada `.jar` de `mods/` y lee su metadata real para saber qué
  mods están activos.
- Recorre `config/` y clasifica cada archivo/carpeta en:
  - **OK** — el mod sigue instalado.
  - **HUÉRFANA** — nadie lo reclama.
  - **INCIERTA** — el nombre pega con más de un mod activo, no se
    toca, queda para que la mires vos.
- Muestra el resumen y pregunta antes de mover un carajo.
- Si decís que sí, mueve (no borra) las huérfanas a una carpeta aparte
  con fecha, más un `report.txt` con el detalle de esa corrida.

Si algo se rompe después, los archivos siguen ahí — los copiás de
vuelta a `config/` y quedan como antes.

## Cómo se usa

1. Bajá `modconfigcleaner.exe` (Releases, más abajo).
2. Ponelo en la raíz de tu instancia, donde están `mods/` y `config/`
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
agarrás la confianza, ya vas confirmando derecho.

### Si no encuentra tu instancia

El `.exe` tiene que estar en la misma carpeta que `mods/` y `config/`,
no adentro de ninguna ni un nivel arriba.

### Ajustar qué cuenta como "en uso"

Al lado del `.exe` se genera `mcc_allowlist.txt`. Ahí metés nombres de
config que siempre hay que dejar en paz — típicamente configs
compartidos entre varios mods que el tool no puede atar a uno solo. El
archivo trae el formato explicado adentro.

## Descarga

[Releases](https://github.com/chomusuke-png/mod-config-cleaner/releases)
del repo.

> Al no estar firmado el `.exe`, Windows (SmartScreen) o el antivirus
> pueden tirar una advertencia la primera vez. Es lo normal con
> programas nuevos sin firmar — el código está todo acá si querés
> revisarlo antes de correrlo.

## A tener en cuenta

- Un mod deshabilitado (`.jar.disabled`) no salva su config: cuenta
  como si el mod no estuviera.
- Nunca borra nada solo, siempre mueve a `_config_backups/<fecha>/`
  dentro de la misma instancia.
- El matching es un heurístico, no es infalible — por eso existe la
  categoría INCIERTA y por eso conviene mirar el reporte antes de
  confirmar, sobre todo las primeras veces.

## Licencia

MIT — ver [LICENSE](LICENSE).
