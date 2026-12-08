#!/bin/sh
# Uso: ./preparar-mapa.sh ruta/al/mapa-original.jpg
# Genera static/img/mapa.jpeg (máx. 1600 px por lado) y static/img/mapa-800.jpeg (máx. 800 px).
# Requiere ImageMagick (en Debian/Ubuntu: sudo apt install imagemagick).
set -e
origen="$1"
[ -f "$origen" ] || { echo "Uso: $0 mapa-original.jpg"; exit 1; }
convert "$origen" -auto-orient -resize 1600x1600\> -strip -interlace Plane -quality 82 static/img/mapa.jpeg
convert "$origen" -auto-orient -resize 800x800\>   -strip -interlace Plane -quality 80 static/img/mapa-800.jpeg
ls -lh static/img/mapa*.jpeg
