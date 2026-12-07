# Valle del Potrero, La Marquesa

Sitio turístico con backend en Go (sin base de datos).

## Ejecutar
    cd potrero-turismo
    go run .
Abre http://localhost:8080 (cambia el puerto con la variable PORT).

## Agregar un botón nuevo
Edita `contenido.go` y añade un `*Nodo` en `Hijos` del nodo donde lo quieras.
Si el nodo tiene `Hijos` se dibujan como botones; si tiene `Items`, como tarjetas.
Puedes anidar tantos niveles como quieras. Para poner una foto real en una tarjeta,
guarda el archivo en `static/img/` y escribe `Imagen: "/img/archivo.jpg"`.
