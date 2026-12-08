# Valle del Potrero, La Marquesa

Sitio turístico mobile-first con backend en Go (sin base de datos).

## Ejecutar
    cd potrero-turismo
    go run .

Al arrancar imprime las direcciones disponibles, por ejemplo:

    En esta computadora: http://localhost:8080
    Desde otros dispositivos de la red: http://192.168.1.45:8080

## Abrirlo desde un teléfono (misma red local)
1. Conecta la computadora y el teléfono al mismo Wi-Fi. Evita la red de invitados:
   muchos routers la aíslan (opción "aislamiento de clientes" / "AP isolation").
2. Abre en el teléfono la dirección "Desde otros dispositivos de la red" (no `localhost`,
   que en el teléfono apunta al propio teléfono). Si salen varias, usa la que empiece igual
   que la IP de tu router (normalmente 192.168.x.x o 10.x.x.x).
3. Si no abre, permite el puerto en el firewall de la computadora:
   - Debian/Ubuntu con ufw: `sudo ufw allow 8080/tcp` (al terminar: `sudo ufw delete allow 8080/tcp`)
   - Windows: acepta el aviso del firewall para redes privadas la primera vez.
   - macOS: acepta el aviso "¿Permitir conexiones entrantes?".
4. Otra IP o puerto:
   - Ver la IP a mano: `hostname -I` (Linux), `ipconfig` (Windows), `ipconfig getifaddr en0` (macOS).
   - Cambiar el puerto: `PORT=9090 go run .`
   - Aceptar solo esta computadora: `ADDR=127.0.0.1 go run .`
5. La IP puede cambiar si el router usa DHCP. Para pruebas largas, reserva la IP en el router.

Las tipografías vienen de Google Fonts: sin internet en el teléfono se usan tipografías del sistema y todo
sigue funcionando.

Para entregar un ejecutable: `go build -o potrero`. Si la carpeta `static/` está junto al programa se sirve
desde disco (puedes cambiar imágenes sin recompilar); si no, usa la copia incluida en el binario.
No expongas este servidor a internet sin HTTPS.

## Temas de identidad (votación de pobladores)
En `contenido.go`, `Temas` contiene las dos líneas: "Entre pinos" (Pina) y "Ondas del valle" (Onda).
La página muestra un selector arriba. También puedes compartir un enlace directo a cada una:
`http://IP:8080/?tema=pino` y `http://IP:8080/?tema=onda`.
Con la decisión tomada: `MostrarSelector: false` y `TemaInicial: "id-ganador"`.

## Agregar un botón nuevo
Edita `contenido.go` y añade un `*Nodo` en `Hijos` del nodo donde lo quieras (puedes anidar niveles).
Con `Hijos` se dibujan botones; con `Items`, tarjetas. Para una foto real en una tarjeta, guarda el archivo
en `static/img/` y escribe `Imagen: "/img/archivo.jpg"` (recomendado 800 × 600 px, JPEG).

## Mapa (pendiente de colocar)
Guarda tu imagen como:
- `static/img/mapa.jpeg`: 1600 × 1200 px (4:3), JPEG calidad ~82, idealmente menos de 500 KB.
- `static/img/mapa-800.jpeg` (opcional): 800 × 600 px, para teléfonos.

Con ImageMagick: `./preparar-mapa.sh mapa-original.jpg` genera ambas. Si el mapa no es 4:3 se ve completo,
con márgenes del color del tema. Al tocarlo se abre en tamaño completo para hacer zoom.

## Fotos de fondo
Cada foto existe en dos tamaños: `nombre-800.jpg` (teléfonos) y `nombre-1600.jpg` (pantallas grandes).
En `contenido.go` se escribe solo `/img/nombre`.
