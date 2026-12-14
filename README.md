# Traductor de libros

Traduce libros completos al español (inglés → español y francés → español) usando un modelo de IA **local**: LM Studio, Unsloth u otro servidor compatible con la API de OpenAI (por ejemplo Ollama). El libro no sale de tu ordenador.

- Formatos de entrada: EPUB, PDF (con texto), DOCX, TXT, HTML y MD.
- Formatos de salida: EPUB, Word (DOCX), PDF, TXT y HTML.
- Vista del original y la traducción lado a lado, con edición, capítulos a elegir, glosario, estilo (fiel, literario, sencillo) y español de España o de Latinoamérica.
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

El `.exe` incluye la carpeta `web/` y un pequeño servidor local (`main.go`) que sirve la página en `127.0.0.1:8765` y reenvía las peticiones únicamente a servidores locales para evitar problemas de CORS.

## Notas

- Los PDF escaneados (imágenes) necesitan OCR antes.
- Un modelo local es más lento y de menor calidad que uno grande en la nube. Con modelos pequeños, usa el estilo «Fiel».
- Sin probar aún con LM Studio y Unsloth reales: si algo falla, abre un issue.
