"use strict";

// La página no conoce secciones concretas: dibuja cualquier Nodo que mande el
// backend (/api/sitio). Los botones nuevos se crean en contenido.go.

const vista = document.getElementById("vista");
const migas = document.getElementById("migas");
const capas = [document.getElementById("capa-a"), document.getElementById("capa-b")];
const sinMovimiento = window.matchMedia("(prefers-reduced-motion: reduce)").matches;

let sitio = null;

// Crea elementos de forma segura (sin innerHTML).
function el(etiqueta, atributos = {}, ...hijos) {
  const nodo = document.createElement(etiqueta);
  for (const [clave, valor] of Object.entries(atributos)) {
    if (valor === undefined || valor === null) continue;
    if (clave === "style") nodo.style.cssText = valor;
    else nodo.setAttribute(clave, valor);
  }
  for (const hijo of hijos.flat()) {
    if (hijo === undefined || hijo === null) continue;
    nodo.append(hijo.nodeType ? hijo : document.createTextNode(hijo));
  }
  return nodo;
}

// ---------- Fondos que se difuminan ----------
let capaActiva = 0;
let claveFondos = "";
let temporizador = null;

function mostrarFondo(src) {
  const siguiente = capas[1 - capaActiva];
  siguiente.style.backgroundImage = `url("${src}")`;
  siguiente.classList.add("visible");
  capas[capaActiva].classList.remove("visible");
  capaActiva = 1 - capaActiva;
}

function fijarFondos(lista) {
  if (!lista || lista.length === 0) return;
  const clave = lista.join("|");
  if (clave === claveFondos) return; // misma vista de fondos: no reinicies la animación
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

// ---------- Navegación por ruta (#/actividades/lanchas) ----------
function buscarCamino(ruta) {
  const partes = ruta.split("/").filter(Boolean);
  let actual = sitio;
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

function render() {
  if (!sitio) return;
  const ruta = location.hash.replace(/^#\/?/, "");
  const camino = buscarCamino(ruta);

  if (!camino) {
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

  // El acento lo hereda del ancestro más cercano que tenga uno.
  const acento = [...camino].reverse().find((n) => n.acento)?.acento;
  if (acento) vista.style.setProperty("--acento", acento);
  else vista.style.removeProperty("--acento");

  // Los fondos también se heredan si la vista no define los suyos.
  const fondos = [...camino].reverse().find((n) => n.fondos && n.fondos.length)?.fondos;
  fijarFondos(fondos);

  const contenido = [];
  if (!esInicio) {
    const padre = camino.length === 2 ? "#/" : rutaDe(camino, camino.length - 2);
    contenido.push(el("a", { class: "volver", href: padre }, "Volver"));
  }
  contenido.push(el("h1", {}, nodo.titulo));
  if (nodo.resumen) contenido.push(el("p", { class: "resumen" }, nodo.resumen));

  if (nodo.hijos && nodo.hijos.length) {
    contenido.push(
      el(
        "div",
        { class: "botones" },
        nodo.hijos.map((h) => {
          const color = h.acento || acento || "#e8833a";
          return el(
            "a",
            { class: "boton", href: rutaDe([...camino, h], camino.length), style: `--c:${color}` },
            el("h2", {}, h.titulo),
            el("p", {}, h.resumen)
          );
        })
      )
    );
  }

  if (nodo.items && nodo.items.length) {
    contenido.push(el("ul", { class: "tarjetas" }, nodo.items.map(tarjeta)));
  }

  const contenedor = el("div", { class: esInicio ? "inicio" : "interior" }, contenido);
  vista.replaceChildren(contenedor);
  pintarMigas(camino);

  // Reinicia la animación de entrada y vuelve arriba al cambiar de vista.
  vista.style.animation = "none";
  void vista.offsetWidth;
  vista.style.animation = "";
  window.scrollTo({ top: 0 });
  document.title = esInicio ? "Valle del Potrero, La Marquesa" : `${nodo.titulo} | Valle del Potrero`;
}

async function iniciar() {
  try {
    const respuesta = await fetch("/api/sitio");
    if (!respuesta.ok) throw new Error(respuesta.status);
    sitio = await respuesta.json();
  } catch (e) {
    vista.replaceChildren(
      el("h1", {}, "No pudimos cargar la página"),
      el("p", { class: "resumen" }, "Revisa tu conexión y recarga la página.")
    );
    return;
  }
  window.addEventListener("hashchange", render);
  render();
}

iniciar();
