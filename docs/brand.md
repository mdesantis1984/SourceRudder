[Español](brand.md) | [English](brand.en.md)

# Sistema visual de SourceRudder

La paleta actual de SourceRudder es **Amanecer** (ver [Paleta Amanecer](#paleta-amanecer-actual)), elegida por el mantenedor el 2026-12-06 para la portada del README y las piezas de difusión. La paleta anterior es el sistema índigo basado en `#6366F1`; sigue documentada aquí y las piezas de campaña existentes aún la usan. El hero detallado del README y las piezas específicas de campaña son assets separados para que cada superficie pública conserve el recorte, el texto y el área segura adecuados.

## Assets principales

| Asset | Uso |
|---|---|
| `assets/brand/sourcerudder-hero-amanecer.png` | Portada actual del README (paleta Amanecer), 1376x768, aprobada por el mantenedor y sin modificar. |
| `assets/brand/sourcerudder-hero-master.png` | Arte fuente de la paleta índigo aprobado por el mantenedor. Debe conservarse sin cambios. |
| `assets/brand/campaign/sourcerudder-hero-indigo.png` | Hero anterior del README (paleta índigo), 1774x887, con cambio exclusivo de paleta. |
| `assets/sourcerudder-social-preview.png` | Imagen aprobada de 1280x640 para GitHub Social Preview. |
| `assets/brand/campaign/sourcerudder-{github,linkedin,youtube}-*.png` | Piezas de campaña en español específicas para cada canal. |
| `assets/brand/campaign/sourcerudder-linkedin-carrusel-*.png` | Carrusel de LinkedIn de seis láminas. |
| `assets/brand/campaign/sourcerudder-icono-master.png` | Ícono de campaña seguro para uso cuadrado y circular. |
| `assets/brand/campaign/sourcerudder-logo-horizontal.png` | Lockup de campaña con fondo transparente. |
| `assets/brand/sourcerudder-{mark,lockup}.svg` | Masters vectoriales editables en índigo. |
| `assets/brand/gentle-ai-banner.webp` | Visual oficial de Gentleman Programming aprobado por el mantenedor para el reconocimiento. |

## Paleta Amanecer (actual)

Paleta elegida por el mantenedor el 2026-12-06 para la portada del README y para las piezas de difusión (video incluido). Imagen de referencia: `assets/brand/sourcerudder-hero-amanecer.png`. Los valores «medidos» salen de muestrear esa imagen; los valores «de diseño» son los que se le pidieron al generador. Usa los valores de diseño como fuente de verdad en piezas nuevas.

### Colores de marca (de diseño)

| Rol | Nombre | Hex | Uso |
|---|---|---|---|
| Fondo principal | Índigo noche | `#1E1B4B` | Fondo de toda pieza |
| Fondo profundo | Azul medianoche | `#0D0E33` | Bordes, esquinas, zonas de texto |
| Acento 1 | Coral | `#FB7185` | Inicio del degradé, iconos, resaltes |
| Acento 2 | Ámbar | `#FBBF24` | Fin del degradé, brillo, luz cálida |
| Texto principal | Blanco | `#FFFFFF` | Título y lema |
| Texto secundario | Lavanda | `#AFACC8` | Subtítulo y texto de apoyo |

### Colores medidos en la imagen

| Zona | Hex |
|---|---|
| Fondo, esquinas | `#0D0E33` |
| Fondo, arriba a la izquierda | `#10113C` |
| Planeta (suelo) | `#141239` |
| «Rudder», inicio del degradé | `#EB6266` |
| «Rudder», medio del degradé | `#EB885B` |
| «Rudder», fin del degradé | `#ECA44E` |
| Resplandor, borde exterior | `#A54359` |
| Resplandor, zona media | `#BA4A5A` |
| Línea del horizonte | `#E49A7F` |
| Ojo del robot, luz | `#FEF2D2` |
| Ojo del robot, anillo | `#DE9363` |
| Relleno de las etiquetas | `#1E1A3A` |
| Borde de las etiquetas | `#A5768A` |
| Fondo de los iconos | `#332E5B` |
| Trazo de los iconos | `#CB9DB2` |
| Subtítulo | `#AFACC8` |

### Degradés

- **Marca** (palabra «Rudder», resaltes): de coral `#EB6266` a naranja `#EB885B` a ámbar `#ECA44E`, de izquierda a derecha.
- **Resplandor de amanecer**: centro cálido claro `#FEF2D2`, pasa por coral `#BA4A5A` y se pierde en el fondo `#0D0E33`. Sale desde atrás del robot, sobre el horizonte.
- **Fondo**: de `#10113C` a `#0D0E33`, casi plano.

### Reglas de uso

- Fondo siempre oscuro; el color cálido va solo en acentos y luz, nunca como fondo completo.
- «Source» en blanco, «Rudder» con el degradé de marca.
- El robot es blanco, con detalles y luces en coral y ámbar.
- Etiquetas: relleno oscuro, borde fino cálido, texto blanco.
- No mezclar con el violeta de la paleta índigo anterior.

### Textos fijos

- Título: SourceRudder
- Lema: Steer every search. See every source.
- Subtítulo: Self-hosted research infrastructure for AI agents
- Etiquetas: 30 MCP tools · 17 search surfaces · No API keys

## Reconstrucción

Ejecuta `scripts/export-brand-assets.sh` para reconstruir y publicar atómicamente la matriz raster. Requiere ImageMagick, Python 3 con Pillow y Noto Sans Regular/Bold. El exportador ejecuta `scripts/build-campaign-assets.py` dentro del directorio temporal antes de reemplazar el árbol de assets completo.

`assets/brand/manifest.json` registra el inventario completo, los límites, el generador, el issue de origen y la procedencia de terceros. `assets/brand/campaign/manifest.json` registra el texto exacto y el SHA-256 de cada pieza de campaña.

## Procedencia y límites

El generador de campaña solo lee `sourcerudder-hero-master.png`; los borradores independientes rechazados no son entradas del proyecto. Mantén las cantidades y los textos del producto ligados a contratos probados. No agregues marcas de proveedores, respaldos, afirmaciones de asociación ni métricas inventadas.

`gentle-ai-banner.webp` es una copia exacta del [asset oficial de Gentleman Programming](https://gentlemanprogramming.com/branding/gentle-ai-banner.webp), suministrada y aprobada por el mantenedor para este reconocimiento. Solo puede redimensionarse o recortarse; no debe recolorearse, redibujarse, retocarse, restilizarse ni recibir texto superpuesto. El reconocimiento circundante establece el límite de no afiliación.

GitHub Social Preview es metadata del repositorio. Después de aprobar la imagen versionada, cárgala por separado en la configuración y verifica el resultado Open Graph público.

## Reconocimiento a la comunidad

[![Banner oficial de Gentle-AI](assets/brand/gentle-ai-banner.webp)](../ACKNOWLEDGEMENTS.md#reconocimiento-a-la-comunidad)

SourceRudder reconoce la enseñanza y la comunidad de [Gentleman Programming](https://gentlemanprogramming.com/#install). Los reconocimientos enlazados incluyen su GitHub oficial y el perfil de LinkedIn de Alan Buscaglia sin implicar respaldo ni afiliación.
