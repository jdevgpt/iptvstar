# IPTVStar

Reproductor web de listas IPTV (M3U/M3U8) de JDev.

- Carga la lista por URL o archivo; se guarda en el dispositivo.
- Grupos, buscador y favoritos.
- **Chromecast**: botón de enviar a la TV (Chrome en móvil/PC).
- **Modo TV**: manejo con el mando en el navegador de la Smart TV (flechas, OK, Atrás, CH+/CH−).
- Instalable y con aviso de nueva versión.

Web: https://jdevgpt.github.io/iptvstar/

## Puente para canales http:// (Cloudflare Worker)

GitHub Pages es https y el navegador bloquea los canales http://. El puente los entrega por https.

1. Crea una cuenta gratis en https://dash.cloudflare.com
2. *Workers & Pages* → *Create* → *Create Worker* → nombre `iptvstar` → *Deploy*.
3. *Edit code*: borra todo y pega `cloudflare/worker.js`. Cambia `CAMBIA_ESTO` por tu clave. *Deploy*.
4. Copia la dirección del Worker (`https://iptvstar.TUNOMBRE.workers.dev`).
5. En IPTVStar → *Lista*: pega la dirección y la clave, y pulsa *Cargar*.

Solo funciona con servidores en puertos que Cloudflare permite (80, 8080, 8880, 2052, 2082, 2086, 2095).

## Puente en el PC (si el servidor usa IPs o puertos raros)

Cloudflare no conecta a IPs directas (error 1003). En ese caso usa el puente del PC:

1. Descarga `puente-pc/IPTVStar-Puente.exe` y ábrelo (Windows: "Más información → Ejecutar de todas formas"; en el cortafuegos, permitir en redes privadas).
2. La ventana muestra una dirección tipo `http://192.168.1.X:8090`. Ábrela en la tele o en el PC.
3. Carga tu lista: los canales pasan por el PC, sin configurar nada más.

Para recompilar: `puente-pc/build.sh` (necesita Go).
