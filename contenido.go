package main

// ---------------------------------------------------------------------------
// TEMAS DE IDENTIDAD
// Cada tema es una línea de identidad completa (colores, logo, mascota, frase).
// Mientras los pobladores eligen, la página muestra un selector para alternar.
// Cuando haya decisión: pon MostrarSelector en false y TemaInicial con el
// id ganador, y el selector desaparece.
// ---------------------------------------------------------------------------

type Colores struct {
	Profundo string `json:"profundo"` // fondos oscuros y texto sobre tarjetas claras
	Medio    string `json:"medio"`    // verde pino / turquesa
	Acento   string `json:"acento"`   // ámbar
	Claro    string `json:"claro"`    // papel de las tarjetas
}

type Tema struct {
	ID            string  `json:"id"`
	Nombre        string  `json:"nombre"`
	Subtitulo     string  `json:"subtitulo"`
	Logo          string  `json:"logo"`
	Mascota       string  `json:"mascota"`
	MascotaNombre string  `json:"mascotaNombre"`
	MascotaObra   string  `json:"mascotaObra"` 
	MascotaTexto  string  `json:"mascotaTexto"`
	Frase         string  `json:"frase"`
	FuenteTitulo  string  `json:"fuenteTitulo"`
	Colores       Colores `json:"colores"`
}

// ---------------------------------------------------------------------------
// CONTENIDO
// ---------------------------------------------------------------------------

// Item es una tarjeta dentro de una vista (un lugar, un hospedaje...).
// Si Imagen está vacía, la página muestra un espacio reservado para la foto.
type Item struct {
	Titulo      string   `json:"titulo"`
	Descripcion string   `json:"descripcion"`
	Imagen      string   `json:"imagen,omitempty"`
	Etiquetas   []string `json:"etiquetas,omitempty"`
}

// Nodo es una vista de la página. Si tiene Hijos, se muestran como botones;
// si tiene Items, como tarjetas. Tipo "mapa" dibuja el mapa con su código QR.
//
// PARA AGREGAR UN BOTÓN NUEVO: añade un Nodo en la lista Hijos del nodo donde
// quieras el botón. No hay que tocar HTML, CSS ni JavaScript.
type Nodo struct {
	Slug    string   `json:"slug"`
	Titulo  string   `json:"titulo"`
	Resumen string   `json:"resumen"`
	Tipo    string   `json:"tipo,omitempty"`   // "" (lista) o "mapa"
	Color   string   `json:"color,omitempty"`  // "acento", "medio" o "claro": franja del botón
	Fondos  []string `json:"fondos,omitempty"` // fotos de fondo, sin tamaño ni extensión
	Hijos   []*Nodo  `json:"hijos,omitempty"`
	Items   []Item   `json:"items,omitempty"`
	Pendiente string `json:"pendiente,omitempty"`
}

// Mapa: la imagen la colocas tú en static/img/ (ver README).
type Mapa struct {
	Imagen      string `json:"imagen"`      // versión grande
	ImagenChica string `json:"imagenChica"` // versión para teléfonos (opcional)
	QR          string `json:"qr"`
	Enlace      string `json:"enlace"` // a dónde lleva el QR
	Alt         string `json:"alt"`
}
type Red struct {
	Nombre string `json:"nombre"`
	URL    string `json:"url"`
	Icono  string `json:"icono"`
}
type Sitio struct {
	Redes           []Red  `json:"redes"`
	Temas           []Tema `json:"temas"`
	TemaInicial     string `json:"temaInicial"`
	MostrarSelector bool   `json:"mostrarSelector"`
	Raiz            *Nodo  `json:"raiz"`
	Mapa            Mapa   `json:"mapa"`
}

// Fotos: se escribe solo el nombre base. La página pide "-800.jpg" en
// pantallas chicas y "-1600.jpg" en pantallas grandes.
const (
	fotoEntrada   = "/img/entrada"
	fotoOrilla    = "/img/lago-orilla"
	fotoPanoramic = "/img/lago-panoramica"
)

func sitio() *Sitio {
	return &Sitio{
		Redes: []Red{
			{Nombre: "Facebook de Valle del Potrero", URL: "https://www.facebook.com/share/18sPEZVM8Y/", Icono: "/img/icono-facebook.svg"},
			{Nombre: "Instagram de Valle del Potrero", URL: "https://www.instagram.com/valle_potrero?utm_source=qr&gwpx=MXRyaWd4dHAzZTFzOA", Icono: "/img/icono-instagram.svg"},
		},
		TemaInicial:     "pino",
		MostrarSelector: true,
		Temas: []Tema{
			{
				ID:            "pino",
				Nombre:        "Entre pinos",
				Subtitulo:     "Bosque, encuentro y orientación.",
				Logo:          "/img/logo-pino.svg",
				Mascota:       "/img/pina.webp",
				MascotaObra:   "/img/pina-obra.webp",
				MascotaNombre: "Pina",
				MascotaTexto:  "Pina es una piña de pino con mapa. Te da la bienvenida y acompaña los juegos de observación para niñas y niños.",
				Frase:         "El Valle, contado por su gente.",
				FuenteTitulo:  `"Source Serif 4", Georgia, "Times New Roman", serif`,
				Colores:       Colores{Profundo: "#173F36", Medio: "#728A60", Acento: "#D79139", Claro: "#FFF6DE"},
			},
			{
				ID:            "onda",
				Nombre:        "Ondas del valle",
				Subtitulo:     "Agua, calma y cuidado compartido.",
				Logo:          "/img/logo-onda.svg",
				Mascota:       "/img/onda.webp",
				MascotaObra:   "/img/onda-obra.webp",
				MascotaNombre: "Onda",
				MascotaTexto:  "Onda es una gota viajera con cantimplora. Acompaña los mensajes de cuidado del lago y señala dónde consultar la información de visita.",
				Frase:         "Escucha las voces del Valle.",
				FuenteTitulo:  `Lato, "Segoe UI", system-ui, sans-serif`,
				Colores:       Colores{Profundo: "#142E53", Medio: "#29A8A4", Acento: "#FFBF49", Claro: "#E3F4F0"},
			},
		},
		Raiz: &Nodo{
			Slug:  "",
			Titulo: "Valle del Potrero",
			Resumen: "Parque ecoturístico en La Marquesa, Estado de México, entre bosque de pino y oyamel, " +
			"con un lago en el centro del valle. Aquí encuentras dónde comer, dónde hospedarte y cómo llegar.",
			Fondos: []string{fotoEntrada, fotoOrilla, fotoPanoramic},
			Hijos:  []*Nodo{comer(), hospedaje(), mapaNodo()},
		},
		Mapa: Mapa{
			Imagen:      "/img/mapa.jpeg",
			ImagenChica: "/img/mapa-800.jpeg",
			QR:          "/img/qr-ubicacion.svg",
			Enlace:      "https://www.google.com/maps/search/?api=1&query=Centro+Recreativo+El+Valle+del+Potrero&query_place_id=ChIJj_m5eFv3zYUR-3WtxXq9zog",
			Alt:         "Mapa del Valle del Potrero",
		},
	}
}
func comer() *Nodo {
	return &Nodo{
		Slug:      "comer",
		Titulo:    "Lugares para comer",
		Resumen:   "Cocinas y fondas del valle.",
		Color:     "acento",
		Fondos:    []string{fotoOrilla},
		Pendiente: "Por ahora no contamos con un catálogo de lugares para comer. Estamos reuniendo la información con quienes atienden en el valle; muy pronto la encontrarás aquí.",
	}
}

func hospedaje() *Nodo {
	return &Nodo{
		Slug:      "hospedaje",
		Titulo:    "Hospedaje",
		Resumen:   "Opciones para pasar la noche en el valle.",
		Color:     "medio",
		Fondos:    []string{fotoEntrada},
		Pendiente: "Por ahora no contamos con un catálogo de hospedaje. Estamos reuniendo la información con quienes atienden en el valle; muy pronto la encontrarás aquí.",
	}
}


func mapaNodo() *Nodo {
	return &Nodo{
		Slug:    "mapa",
		Titulo:  "Mapa y cómo llegar",
		Resumen: "Consulta el mapa del valle o escanea el código para abrir la ubicación en tu teléfono.",
		Tipo:    "mapa",
		Color:   "claro",
		Fondos:  []string{fotoPanoramic},
	}
}
