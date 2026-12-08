"use strict";

// La página no conoce secciones concretas: dibuja cualquier Nodo que mande el
// backend (/api/sitio). Los botones nuevos se crean en contenido.go.

const vista = document.getElementById("vista");
const migas = document.getElementById("migas");
const selector = document.getElementById("selector");
const logoCabecera = document.getElementById("logo-cabecera");
const frase = document.getElementById("frase");
const redes = document.getElementById("redes");
const capas = [document.getElementById("capa-a"), document.getElementById("capa-b")];
const sinMovimiento = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
const COLORES = ["acento", "medio", "claro"];

let datos = null;
let tema = null;

// Crea elementos de forma segura (sin innerHTML).
function el(etiqueta, atributos = {}, ...hijos) {
	const nodo = document.createElement(etiqueta);
	for (const [clave, valor] of Object.entries(atributos)) {
		if (valor === undefined || valor === null || valor === false) continue;
		nodo.setAttribute(clave, valor === true ? "" : valor);
	}
	for (const hijo of hijos.flat()) {
		if (hijo === undefined || hijo === null) continue;
		nodo.append(hijo.nodeType ? hijo : document.createTextNode(hijo));
	}
	return nodo;
}

// ---------- Almacenamiento (puede fallar en modo privado) ----------
function leerTemaGuardado() {
	try { return localStorage.getItem("tema"); } catch (e) { return null; }
}
function guardarTema(id) {
	try { localStorage.setItem("tema", id); } catch (e) { /* sin almacenamiento: no pasa nada */ }
}

// ---------- Fondos que se difuminan ----------
let capaActiva = 0;
let claveFondos = "";
let temporizador = null;

function archivoFondo(base) {
	const px = window.innerWidth * (window.devicePixelRatio || 1);
	return `${base}-${px > 900 ? 1600 : 800}.jpg`;
}

function mostrarFondo(base) {
	const siguiente = capas[1 - capaActiva];
	siguiente.style.backgroundImage = `url("${archivoFondo(base)}")`;
	siguiente.classList.add("visible");
	capas[capaActiva].classList.remove("visible");
	capaActiva = 1 - capaActiva;
}

function fijarFondos(lista) {
	if (!lista || lista.length === 0) return;
	const clave = lista.join("|");
	if (clave === claveFondos) return; // mismos fondos: no reinicies la animación
	claveFondos = clave;
	clearInterval(temporizador);
	let i = 0;
	mostrarFondo(lista[0]);
	if (lista.length > 1 && !sinMovimiento) {
		temporizador = setInterval(() => {
			i = (i + 1) % lista.length;
			mostrarFondo(lista[i]);
		}, 9000);
	}
}

// ---------- Temas de identidad ----------
function aplicarTema(id, { guardar = true, repintar = true } = {}) {
	tema = datos.temas.find((t) => t.id === id) || datos.temas[0];
	const raiz = document.documentElement;
	raiz.dataset.tema = tema.id;
	raiz.style.setProperty("--profundo", tema.colores.profundo);
	raiz.style.setProperty("--medio", tema.colores.medio);
	raiz.style.setProperty("--acento", tema.colores.acento);
	raiz.style.setProperty("--claro", tema.colores.claro);
	raiz.style.setProperty("--fuente-titulo", tema.fuenteTitulo);
	document.querySelector('meta[name="theme-color"]').setAttribute("content", tema.colores.profundo);

	logoCabecera.src = tema.logo;
	frase.textContent = tema.frase;
	selector.querySelectorAll(".opcion").forEach((b) =>
		b.setAttribute("aria-checked", String(b.dataset.id === tema.id))
	);

	if (guardar) {
		guardarTema(tema.id);
		// Deja el tema en la dirección para poder compartir el enlace con ?tema=onda
		const url = new URL(location.href);
		url.searchParams.set("tema", tema.id);
		history.replaceState(null, "", url);
	}
	if (repintar) render({ subir: false });
}

function pintarSelector() {
	selector.replaceChildren();
	if (!datos.mostrarSelector || datos.temas.length < 2) {
		selector.hidden = true;
		return;
	}
	selector.hidden = false;
	datos.temas.forEach((t) => {
		const boton = el(
			"button",
			{ type: "button", class: "opcion", role: "radio", "aria-checked": "false", "data-id": t.id },
			el("img", { src: t.mascota, alt: "", width: 36, height: 36 }),
			t.nombre
		);
		boton.addEventListener("click", () => aplicarTema(t.id));
		selector.append(boton);
	});
}

// ---------- Navegación por ruta (#/comer) ----------
function buscarCamino(ruta) {
	const partes = ruta.split("/").filter(Boolean);
	let actual = datos.raiz;
	const camino = [actual];
	for (const parte of partes) {
		actual = (actual.hijos || []).find((h) => h.slug === parte);
		if (!actual) return null;
		camino.push(actual);
	}
	return camino;
}

function rutaDe(camino, hasta) {
	return "#/" + camino.slice(1, hasta + 1).map((n) => n.slug).join("/");
}

function pintarMigas(camino) {
	migas.replaceChildren();
	if (camino.length === 1) return;
	const lista = el("ol");
	camino.forEach((nodo, i) => {
		const ultimo = i === camino.length - 1;
		const contenido = ultimo
			? el("span", { "aria-current": "page" }, nodo.titulo)
			: el("a", { href: i === 0 ? "#/" : rutaDe(camino, i) }, i === 0 ? "Inicio" : nodo.titulo);
		lista.append(el("li", {}, contenido));
	});
	migas.append(lista);
}

// ---------- Componentes ----------
function tarjeta(item) {
	const imagen = item.imagen
		? el("img", { class: "foto", src: item.imagen, alt: item.titulo, loading: "lazy" })
		: el("div", { class: "pendiente", role: "img", "aria-label": "Foto pendiente" }, "Aquí va la foto");
	return el(
		"li",
		{ class: "tarjeta" },
		imagen,
		el(
			"div",
			{ class: "texto" },
			el("h3", {}, item.titulo),
			el("p", {}, item.descripcion),
			item.etiquetas && item.etiquetas.length
			? el("ul", { class: "etiquetas" }, item.etiquetas.map((t) => el("li", {}, t)))
			: null
		)
	);
}

function botones(hijos, camino) {
	return el(
		"div",
		{ class: "botones" },
		hijos.map((h) => {
			const rol = COLORES.includes(h.color) ? h.color : "acento";
			return el(
				"a",
				{ class: "boton", href: rutaDe([...camino, h], camino.length), style: `--c:var(--${rol})` },
				el("h2", {}, h.titulo),
				el("p", {}, h.resumen)
			);
		})
	);
}

function portada(nodo) {
	return el(
		"section",
		{ class: "portada" },
		el("h1", {}, el("img", { class: "logo-grande", src: tema.logo, alt: "Valle del Potrero, parque ecoturístico" })),
		el(
			"div",
			{ class: "cuerpo" },
			el("p", { class: "lema" }, tema.nombre),
			el("p", { class: "subtitulo" }, tema.subtitulo),
			el("p", { class: "resumen" }, nodo.resumen)
		),
		el(
			"figure",
			{ class: "mascota" },
			el("img", { src: tema.mascota, alt: `${tema.mascotaNombre}, mascota propuesta`, width: 280, loading: "eager" }),
			el("figcaption", {}, el("strong", {}, tema.mascotaNombre), tema.mascotaTexto)
		)
	);
}

// Mapa: la imagen la coloca el equipo en static/img/. Mientras no exista se ve un espacio reservado.
function mapa() {
	const m = datos.mapa;
	const marco = el("figure", { class: "mapa-marco" });
	const pendiente = el(
		"div",
		{ class: "mapa-pendiente" },
		el("p", {}, "Aquí va el mapa. Guarda el archivo como mapa.jpeg en static/img/ (1600 × 1200 px).")
	);
	const img = el("img", { alt: m.alt, decoding: "async" });
	if (m.imagenChica) img.setAttribute("srcset", `${m.imagenChica} 800w, ${m.imagen} 1600w`);
	img.setAttribute("sizes", "(min-width: 56rem) 66vw, 100vw");
	img.src = m.imagen;

	// El enlace a tamaño completo solo aparece cuando la imagen existe.
	const enlace = el("a", { href: m.imagen, target: "_blank", rel: "noopener", hidden: true, "aria-label": "Abrir el mapa en tamaño completo" }, img);

	let probandoPrincipal = false;
	img.addEventListener("load", () => {
		enlace.hidden = false;
		marco.classList.add("cargado");
	});
	img.addEventListener("error", () => {
		// Si falta la versión chica, prueba solo con la grande antes de mostrar el espacio reservado.
		if (!probandoPrincipal && img.hasAttribute("srcset")) {
			probandoPrincipal = true;
			img.removeAttribute("srcset");
			img.src = m.imagen;
		}
	});

	marco.append(pendiente, enlace);

	const qr = el(
		"aside",
		{ class: "qr-tarjeta", "aria-label": "Código QR de la ubicación" },
		el("img", { class: "guia", src: tema.mascota, alt: "" }),
		el("h2", {}, "Llévate la ubicación"),
		el("img", { class: "qr", src: m.qr, alt: "Código QR que abre la ubicación del Valle del Potrero en Google Maps", width: 224, height: 224 }),
		el("p", {}, "Escanea el código con la cámara de tu teléfono."),
		el("a", { class: "accion", href: m.enlace, target: "_blank", rel: "noopener" }, "Abrir en Google Maps")
	);

	return el("div", { class: "mapa" }, marco, qr);
}
function obra(nodo) {
  return el(
    "section",
    { class: "obra" },
    el("img", { class: "obra-mascota", src: tema.mascotaObra, alt: `${tema.mascotaNombre}, con casco de obra`, width: 320, height: 320 }),
    el("p", { class: "obra-leyenda" }, nodo.pendiente)
  );
}

function pintarRedes() {
  redes.replaceChildren();
  if (!datos.redes || datos.redes.length === 0) {
    redes.hidden = true;
    return;
  }
  redes.hidden = false;
  datos.redes.forEach((r) =>
    redes.append(
      el(
        "a",
        { href: r.url, target: "_blank", rel: "noopener noreferrer", "aria-label": `${r.nombre} (se abre en otra pestaña)` },
        el("img", { src: r.icono, alt: "", width: 44, height: 44 })
      )
    )
  );
}
// ---------- Vista actual ----------
function render({ subir = true } = {}) {
	if (!datos) return;
	const ruta = location.hash.replace(/^#\/?/, "");
	const camino = buscarCamino(ruta);

	if (!camino) {
		document.body.classList.remove("inicio");
		vista.replaceChildren(
			el("h1", {}, "No encontramos esa página"),
			el("p", { class: "resumen" }, "Puede que el enlace haya cambiado."),
			el("a", { class: "volver", href: "#/", style: "margin-top:1.5rem" }, "Ir al inicio")
		);
		migas.replaceChildren();
		return;
	}

	const nodo = camino[camino.length - 1];
	const esInicio = camino.length === 1;
	document.body.classList.toggle("inicio", esInicio);

	// Los fondos se heredan del ancestro más cercano que defina alguno.
	const fondos = [...camino].reverse().find((n) => n.fondos && n.fondos.length)?.fondos;
	fijarFondos(fondos);

	const contenido = [];
	if (esInicio) {
		contenido.push(portada(nodo));
	} else {
		const padre = camino.length === 2 ? "#/" : rutaDe(camino, camino.length - 2);
		contenido.push(el("a", { class: "volver", href: padre }, "Volver"));
		contenido.push(el("h1", {}, nodo.titulo));
		if (nodo.resumen) contenido.push(el("p", { class: "resumen" }, nodo.resumen));
	}

	if (nodo.hijos && nodo.hijos.length) contenido.push(botones(nodo.hijos, camino));
	if (nodo.tipo === "mapa") contenido.push(mapa());
	if (nodo.items && nodo.items.length) contenido.push(el("ul", { class: "tarjetas" }, nodo.items.map(tarjeta)));
	else if (nodo.pendiente) contenido.push(obra(nodo));

	vista.replaceChildren(...contenido);
	pintarMigas(camino);
	document.title = esInicio ? "Valle del Potrero, La Marquesa" : `${nodo.titulo} | Valle del Potrero`;

	if (subir) {
		// Reinicia la animación de entrada y vuelve arriba al cambiar de vista.
		vista.style.animation = "none";
		void vista.offsetWidth;
		vista.style.animation = "";
		window.scrollTo({ top: 0 });
	}
}

async function iniciar() {
	try {
		const respuesta = await fetch("/api/sitio");
		if (!respuesta.ok) throw new Error(respuesta.status);
		datos = await respuesta.json();
	} catch (e) {
		vista.replaceChildren(
			el("h1", {}, "No pudimos cargar la página"),
			el("p", { class: "resumen" }, "Revisa tu conexión y recarga la página.")
		);
		return;
	}

	pintarSelector();
	pintarRedes();
	const deUrl = new URL(location.href).searchParams.get("tema");
	const elegido = [deUrl, leerTemaGuardado(), datos.temaInicial].find((id) => id && datos.temas.some((t) => t.id === id));
	// Si el selector está apagado, manda el tema inicial definido en el backend.
	aplicarTema(datos.mostrarSelector ? elegido : datos.temaInicial, { guardar: false, repintar: false });

	window.addEventListener("hashchange", () => render());
	render();
}

iniciar();
