package main

// Item es una tarjeta dentro de una vista (un lugar, un hotel, un operador...).
// Si Imagen está vacía, la página muestra un espacio reservado para la foto.
type Item struct {
	Titulo      string   `json:"titulo"`
	Descripcion string   `json:"descripcion"`
	Imagen      string   `json:"imagen,omitempty"`
	Etiquetas   []string `json:"etiquetas,omitempty"`
}

// Nodo es una vista de la página. Si tiene Hijos, se muestran como botones;
// si tiene Items, se muestran como tarjetas. Puede tener ambos.
//
// PARA AGREGAR UN BOTÓN NUEVO: añade un Nodo en la lista Hijos del nodo
// donde quieras el botón. No hay que tocar HTML, CSS ni JavaScript.
type Nodo struct {
	Slug    string   `json:"slug"`
	Titulo  string   `json:"titulo"`
	Resumen string   `json:"resumen"`
	Acento  string   `json:"acento,omitempty"`  // color del botón; los hijos lo heredan
	Fondos  []string `json:"fondos,omitempty"`  // fotos de fondo; si hay varias, se alternan
	Hijos   []*Nodo  `json:"hijos,omitempty"`
	Items   []Item   `json:"items,omitempty"`
}

const (
	fotoLanchas = "/img/lago-lanchas.png"
	fotoPato    = "/img/lago-pato.png"
	fotoGotcha  = "/img/gotcha.png"
	fotoKarts   = "/img/karts.png"
)

func sitio() *Nodo {
	return &Nodo{
		Slug:   "",
		Titulo: "Valle del Potrero",
		Resumen: "Un valle de bosque de pino y oyamel en La Marquesa, Estado de México, " +
			"con un lago donde se rema en lancha, pistas de go karts y una cancha de gotcha. " +
			"Aquí encuentras dónde comer, dónde quedarte y qué hacer en un fin de semana lejos de la ciudad.",
		Fondos: []string{fotoLanchas, fotoPato, fotoKarts, fotoGotcha},
		Hijos: []*Nodo{
			comer(),
			hospedaje(),
			actividades(),
		},
	}
}

func comer() *Nodo {
	return &Nodo{
		Slug:    "comer",
		Titulo:  "Lugares para comer",
		Resumen: "Cocinas y fondas cerca del valle. Reemplaza estos datos con los lugares reales.",
		Acento:  "#b5573a",
		Fondos:  []string{fotoPato},
		Items: []Item{
			{Titulo: "Lugar para comer 1", Descripcion: "Escribe aquí el tipo de comida, el horario y el rango de precios.", Etiquetas: []string{"Quesadillas"}},
			{Titulo: "Lugar para comer 2", Descripcion: "Escribe aquí el tipo de comida, el horario y el rango de precios.", Etiquetas: []string{"Trucha"}},
			{Titulo: "Lugar para comer 3", Descripcion: "Escribe aquí el tipo de comida, el horario y el rango de precios.", Etiquetas: []string{"Barbacoa"}},
			{Titulo: "Lugar para comer 4", Descripcion: "Escribe aquí el tipo de comida, el horario y el rango de precios.", Etiquetas: []string{"Antojitos"}},
			{Titulo: "Lugar para comer 5", Descripcion: "Escribe aquí el tipo de comida, el horario y el rango de precios.", Etiquetas: []string{"Café y postres"}},
		},
	}
}

func hospedaje() *Nodo {
	return &Nodo{
		Slug:    "hospedaje",
		Titulo:  "Hospedaje",
		Resumen: "Opciones para pasar la noche en el bosque. Reemplaza estos datos con los lugares reales.",
		Acento:  "#3f7d6b",
		Fondos:  []string{fotoLanchas},
		Items: []Item{
			{Titulo: "Hospedaje 1", Descripcion: "Escribe aquí el tipo de alojamiento, la capacidad y el precio por noche.", Etiquetas: []string{"Cabañas"}},
			{Titulo: "Hospedaje 2", Descripcion: "Escribe aquí el tipo de alojamiento, la capacidad y el precio por noche.", Etiquetas: []string{"Hotel"}},
			{Titulo: "Hospedaje 3", Descripcion: "Escribe aquí el tipo de alojamiento, la capacidad y el precio por noche.", Etiquetas: []string{"Zona de campamento"}},
			{Titulo: "Hospedaje 4", Descripcion: "Escribe aquí el tipo de alojamiento, la capacidad y el precio por noche.", Etiquetas: []string{"Cabañas familiares"}},
			{Titulo: "Hospedaje 5", Descripcion: "Escribe aquí el tipo de alojamiento, la capacidad y el precio por noche.", Etiquetas: []string{"Casa de campo"}},
		},
	}
}

func actividades() *Nodo {
	return &Nodo{
		Slug:    "actividades",
		Titulo:  "Actividades turísticas",
		Resumen: "Tres planes para el día. Elige uno para ver los lugares que lo ofrecen.",
		Acento:  "#e8833a",
		Fondos:  []string{fotoKarts, fotoGotcha, fotoPato},
		Hijos: []*Nodo{
			{
				Slug:    "lanchas",
				Titulo:  "Paseos en lancha",
				Resumen: "Remar por el lago con el bosque alrededor. Reemplaza estos datos con los operadores reales.",
				Fondos:  []string{fotoLanchas, fotoPato},
				Items: []Item{
					{Titulo: "Paseo en lancha 1", Descripcion: "Escribe aquí duración del paseo, capacidad por lancha y precio.", Etiquetas: []string{"Lancha de remos"}},
					{Titulo: "Paseo en lancha 2", Descripcion: "Escribe aquí duración del paseo, capacidad por lancha y precio.", Etiquetas: []string{"Lancha de pato"}},
					{Titulo: "Paseo en lancha 3", Descripcion: "Escribe aquí duración del paseo, capacidad por lancha y precio.", Etiquetas: []string{"Paseo familiar"}},
				},
			},
			{
				Slug:    "go-karts",
				Titulo:  "Go karts",
				Resumen: "Carreras en pista al aire libre. Reemplaza estos datos con los operadores reales.",
				Fondos:  []string{fotoKarts},
				Items: []Item{
					{Titulo: "Pista de go karts 1", Descripcion: "Escribe aquí número de vueltas, edad mínima y precio.", Etiquetas: []string{"Adultos"}},
					{Titulo: "Pista de go karts 2", Descripcion: "Escribe aquí número de vueltas, edad mínima y precio.", Etiquetas: []string{"Infantil"}},
					{Titulo: "Pista de go karts 3", Descripcion: "Escribe aquí número de vueltas, edad mínima y precio.", Etiquetas: []string{"Carreras en grupo"}},
				},
			},
			{
				Slug:    "gotcha",
				Titulo:  "Gotcha",
				Resumen: "Partidas en campo con muros y trincheras. Reemplaza estos datos con los operadores reales.",
				Fondos:  []string{fotoGotcha},
				Items: []Item{
					{Titulo: "Campo de gotcha 1", Descripcion: "Escribe aquí tipo de partida, equipo incluido y precio por persona.", Etiquetas: []string{"Equipo incluido"}},
					{Titulo: "Campo de gotcha 2", Descripcion: "Escribe aquí tipo de partida, equipo incluido y precio por persona.", Etiquetas: []string{"Grupos grandes"}},
					{Titulo: "Campo de gotcha 3", Descripcion: "Escribe aquí tipo de partida, equipo incluido y precio por persona.", Etiquetas: []string{"Paquete con comida"}},
				},
			},
		},
	}
}
