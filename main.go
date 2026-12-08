package main

import (
	"bytes"
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"

	"github.com/boombuler/barcode"
	"github.com/boombuler/barcode/qr"
)

//go:embed static
var staticFS embed.FS

func main() {
	web := archivosEstaticos()

	mux := http.NewServeMux()

	// Todo el contenido del sitio sale de contenido.go.
	mux.HandleFunc("/api/sitio", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache")
		if err := json.NewEncoder(w).Encode(sitio()); err != nil {
			http.Error(w, "no se pudo generar el contenido", http.StatusInternalServerError)
		}
	})

	// QR que apunta a la IP de LAN actual (la que ven los teléfonos).
	// Se puede forzar el destino con /api/qr?url=http://algo
	mux.HandleFunc("/api/qr", func(w http.ResponseWriter, r *http.Request) {
		puerto := os.Getenv("PORT")
		if puerto == "" {
			puerto = "8080"
		}
		base := "http://localhost:" + puerto
		if urls := direccionesLocales(puerto); len(urls) > 0 {
			base = urls[0]
		}
		if forzada := r.URL.Query().Get("url"); forzada != "" {
			base = forzada
		}
		svg, err := qrSVG(base)
		if err != nil {
			http.Error(w, "no se pudo generar el QR", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "image/svg+xml")
		w.Header().Set("Cache-Control", "no-store")
		w.Write(svg)
	})

	mux.Handle("/", http.FileServer(http.FS(web)))

	puerto := os.Getenv("PORT")
	if puerto == "" {
		puerto = "8080"
	}
	// ADDR vacío = todas las interfaces, así otros dispositivos de la red local
	// pueden entrar. Usa ADDR=127.0.0.1 para aceptar solo esta computadora.
	escucha := os.Getenv("ADDR") + ":" + puerto

	log.Printf("Valle del Potrero listo")
	log.Printf("  En esta computadora: http://localhost:%s", puerto)
	if os.Getenv("ADDR") == "" {
		for _, url := range direccionesLocales(puerto) {
			log.Printf("  Desde otros dispositivos de la red: %s", url)
		}
	}
	log.Fatal(http.ListenAndServe(escucha, cabeceras(mux)))
}

// Si existe la carpeta ./static junto al programa, se sirve desde disco: así
// puedes colocar mapa.jpeg o editar CSS sin recompilar. Si no existe, se usan
// los archivos incluidos dentro del binario.
func archivosEstaticos() fs.FS {
	if info, err := os.Stat("static"); err == nil && info.IsDir() {
		log.Printf("Sirviendo archivos desde ./static (cambios visibles al recargar)")
		return os.DirFS("static")
	}
	sub, err := fs.Sub(staticFS, "static")
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("Sirviendo archivos incluidos en el binario")
	return sub
}

func cabeceras(siguiente http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		siguiente.ServeHTTP(w, r)
	})
}

// direccionesLocales lista las direcciones IPv4 de esta computadora en la red
// local, excluyendo las de Docker y otras redes virtuales. Las que parecen de
// casa (192.168.x.x, 10.x.x.x) van primero.
func direccionesLocales(puerto string) []string {
	var caseras, otras []string
	interfaces, err := net.Interfaces()
	if err != nil {
		return nil
	}
	for _, ifc := range interfaces {
		if ifc.Flags&net.FlagUp == 0 || ifc.Flags&net.FlagLoopback != 0 {
			continue
		}
		// Descartar interfaces virtuales típicas de Docker/VM.
		if esInterfazVirtual(ifc.Name) {
			continue
		}
		direcciones, err := ifc.Addrs()
		if err != nil {
			continue
		}
		for _, d := range direcciones {
			red, ok := d.(*net.IPNet)
			if !ok {
				continue
			}
			ip4 := red.IP.To4()
			if ip4 == nil {
				continue
			}
			// Descartar rangos que no son de LAN doméstica real.
			if esIPVirtual(ip4) {
				continue
			}
			url := fmt.Sprintf("http://%s:%s", ip4, puerto)
			if esIPCasera(ip4) {
				caseras = append(caseras, url)
			} else {
				otras = append(otras, url)
			}
		}
	}
	return append(caseras, otras...)
}

// esInterfazVirtual detecta nombres típicos de Docker, puentes y VMs.
func esInterfazVirtual(nombre string) bool {
	switch {
	case nombre == "docker0",
		nombre == "br-0", // algunos sistemas usan br-xxxx
		len(nombre) > 4 && nombre[:4] == "br-",
		len(nombre) > 4 && nombre[:4] == "veth",
		len(nombre) > 3 && nombre[:3] == "vir",
		len(nombre) > 3 && nombre[:3] == "vbox",
		len(nombre) > 3 && nombre[:3] == "vmnet":
		return true
	}
	return false
}

// esIPVirtual descarta los rangos que Docker y otras redes internas usan por
// defecto, para que el QR no apunte a una IP que el teléfono no puede alcanzar.
func esIPVirtual(ip net.IP) bool {
	// 172.16.0.0/12 cubre 172.16.x.x – 172.31.x.x, donde vive Docker por defecto.
	if ip[0] == 172 && ip[1] >= 16 && ip[1] <= 31 {
		return true
	}
	// 169.254.0.0/16 (link-local) no sirve para QR.
	if ip[0] == 169 && ip[1] == 254 {
		return true
	}
	return false
}

// esIPCasera marca las que suelen ser la red WiFi/ethernet de casa.
func esIPCasera(ip net.IP) bool {
	if ip[0] == 192 && ip[1] == 168 {
		return true
	}
	if ip[0] == 10 {
		return true
	}
	return false
}

// qrSVG genera un QR en SVG (vectorial, sin dependencias de imágenes) para la
// URL indicada.
func qrSVG(contenido string) ([]byte, error) {
	codigo, err := qr.Encode(contenido, qr.M, qr.Auto)
	if err != nil {
		return nil, err
	}
	codigo, err = barcode.Scale(codigo, 256, 256)
	if err != nil {
		return nil, err
	}
	var b bytes.Buffer
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 256 256" shape-rendering="crispEdges">`)
	b.WriteString(`<rect width="256" height="256" fill="#fff"/>`)
	for y := 0; y < 256; y++ {
		for x := 0; x < 256; x++ {
			if r, _, _, _ := codigo.At(x, y).RGBA(); r == 0 {
				b.WriteString(fmt.Sprintf(`<rect x="%d" y="%d" width="1" height="1" fill="#000"/>`, x, y))
			}
		}
	}
	b.WriteString(`</svg>`)
	return b.Bytes(), nil
}
