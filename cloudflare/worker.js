// IPTVStar - Puente (proxy) para Cloudflare Workers
// Permite ver en el navegador canales http:// desde la web https://
// 1) Cambia CLAVE por una palabra secreta tuya (la misma que pondrás en la app).
// 2) Pega este código en tu Worker y pulsa "Deploy".

const CLAVE = 'CAMBIA_ESTO';

const CORS = {
  'Access-Control-Allow-Origin': '*',
  'Access-Control-Allow-Methods': 'GET, HEAD, OPTIONS',
  'Access-Control-Allow-Headers': 'Range, Content-Type',
  'Access-Control-Expose-Headers': 'Content-Length, Content-Range, Content-Type',
};

export default {
  async fetch(request) {
    try {
      return await handle(request);
    } catch (e) {
      return txt('ERROR en el puente: ' + (e && e.message), 500);
    }
  },
};

async function handle(request) {
  {
    if (request.method === 'OPTIONS') return new Response(null, { headers: CORS });
    const me = new URL(request.url);
    const target = me.searchParams.get('url');
    if (!target) return txt('IPTVStar: puente funcionando ✔', 200);
    if (CLAVE && me.searchParams.get('k') !== CLAVE) return txt('Clave incorrecta', 403);
    if (!/^https?:\/\//i.test(target)) return txt('URL no válida', 400);

    const host = new URL(target).hostname;
    if (/^\d+\.\d+\.\d+\.\d+$/.test(host)) return txt('ERROR IP: el servidor de tu lista usa una IP (' + host + ') y Cloudflare no deja conectar a IPs directas.', 502);

    const headers = { 'User-Agent': 'VLC/3.0.20 LibVLC/3.0.20' };
    const range = request.headers.get('Range');
    if (range) headers.Range = range;

    let up;
    try {
      up = await fetch(target, { headers, redirect: 'follow' });
    } catch (e) {
      return txt('No se pudo conectar con el servidor: ' + e.message, 502);
    }

    if (up.status >= 400) {
      const t = (await up.text().catch(() => '')).slice(0, 200);
      return txt('ERROR ' + up.status + ' del servidor IPTV' + (up.url !== target ? ' (redirigido a ' + new URL(up.url).host + ')' : '') + ': ' + t, up.status);
    }

    const ct = up.headers.get('Content-Type') || '';
    const isPlaylist = /mpegurl/i.test(ct) || /\.m3u8(\?|$)/i.test(new URL(up.url).pathname);

    if (isPlaylist) {
      const body = await up.text();
      // Solo reescribimos listas HLS (no la lista de canales M3U)
      if (body.includes('#EXT-X-')) {
        const base = up.url;
        const wrap = u => me.origin + '/?k=' + encodeURIComponent(CLAVE) + '&url=' + encodeURIComponent(new URL(u, base).href);
        const out = body.split('\n').map(l => {
          const t = l.trim();
          if (!t) return l;
          if (t.startsWith('#')) return l.replace(/URI="([^"]+)"/g, (m, u) => 'URI="' + wrap(u) + '"');
          return wrap(t);
        }).join('\n');
        return new Response(out, { status: up.status, headers: { ...CORS, 'Content-Type': 'application/vnd.apple.mpegurl', 'Cache-Control': 'no-cache' } });
      }
      return new Response(body, { status: up.status, headers: { ...CORS, 'Content-Type': ct || 'text/plain' } });
    }

    const h = new Headers(CORS);
    for (const k of ['Content-Type', 'Content-Length', 'Content-Range', 'Accept-Ranges', 'Cache-Control']) {
      const v = up.headers.get(k);
      if (v) h.set(k, v);
    }
    return new Response(up.body, { status: up.status, headers: h });
  }
}

function txt(t, s) {
  return new Response(t, { status: s, headers: { ...CORS, 'Content-Type': 'text/plain; charset=utf-8' } });
}
