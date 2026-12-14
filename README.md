# Traductor de libros

Traduce libros completos al español (inglés → español y francés → español) usando un modelo de IA **local** (LM Studio, Unsloth u otro servidor compatible con la API de OpenAI, como Ollama), donde el libro no sale de tu ordenador. Opcionalmente puedes usar **Claude, OpenAI o Gemini** con tu clave API (el texto se envía a ese proveedor y se factura según su tarifa).

- Formatos de entrada: EPUB, PDF (con texto), DOCX, TXT, HTML y MD.
- Formatos de salida: **el mismo formato del original, conservando la maquetación** (imágenes, gráficos, estilos, tablas, párrafos, cursivas, enlaces), o reconstruido como EPUB, Word, PDF, TXT o HTML.
  - EPUB, DOCX y HTML: se edita el propio archivo, solo cambia el texto.
  - PDF: se borra el texto original de la página (no se tapa con blanco) y se escribe la traducción en su sitio, con el mismo color. Se conservan imágenes, gráficos y fondos. Límites: el texto dentro de imágenes no se traduce, la tipografía es Times, y en páginas escaneadas con capa OCR o con texto girado se usa un rectángulo blanco como alternativa.
- Vista del original y la traducción lado a lado, con edición, capítulos a elegir, glosario, estilo (fiel, literario, sencillo) y español de España o de Latinoamérica.
- Contador de **tokens por segundo** en vivo y medio, para comparar modelos.
- El avance se guarda en el navegador, así que puedes pausar y seguir.

## Uso en Windows

1. Descarga `dist/TraductorDeLibros.exe` y haz doble clic. Se abre en tu navegador (Windows puede avisar con SmartScreen porque no está firmado: «Más información» → «Ejecutar de todos modos»).
2. Enciende el servidor de tu programa:
   - **LM Studio**: carga un modelo y activa el servidor en la pestaña Developer (puerto 1234).
   - **Unsloth**: arranca su servidor (por defecto 8888) y crea una clave API en Settings → API.
3. En la app, en «Modelo de IA», elige el programa, pulsa «Buscar modelos», selecciona uno y traduce.

## Compilar

Requiere Go 1.24 o superior.

```sh
GOOS=windows GOARCH=amd64 go build -ldflags="-s -w" -o dist/TraductorDeLibros.exe .
```

El `.exe` incluye la carpeta `web/` y un pequeño servidor local (`main.go`) que sirve la página en `127.0.0.1:8765` y reenvía las peticiones, en streaming, solo a servidores locales y a api.anthropic.com, api.openai.com y generativelanguage.googleapis.com, para evitar problemas de CORS. Las claves API se guardan solo en el navegador de tu equipo.

## Notas

- Los PDF escaneados (imágenes) necesitan OCR antes.
- Un modelo local es más lento y de menor calidad que uno grande en la nube. Con modelos pequeños, usa el estilo «Fiel».
- Sin probar aún con LM Studio, Unsloth ni las APIs de nube reales (el streaming a través del proxy sí está probado con un servidor simulado): si algo falla, abre un issue.
- Si conviertes un PDF a EPUB, Word, PDF reconstruido o HTML, la app recorta las imágenes y los gráficos de cada página y los coloca entre los párrafos en el orden de la página. Un PDF a EPUB nunca será una copia exacta de la maquetación: para eso usa «Con el formato original».
