// OpenTepache: mejoras opcionales (specs/006-repo-website, FR-018). Sin este
// script el sitio funciona igual: los botones de copiar y de tema no aparecen.
(function () {
  "use strict";
  var root = document.documentElement;
  var KEY = "opentepache-theme";

  // El tema elegido se aplica antes de pintar, para no parpadear.
  try {
    var saved = localStorage.getItem(KEY);
    if (saved === "light" || saved === "dark") root.setAttribute("data-theme", saved);
  } catch (e) { /* almacenamiento bloqueado: se sigue al sistema */ }

  function current() {
    var t = root.getAttribute("data-theme");
    if (t) return t;
    return window.matchMedia && window.matchMedia("(prefers-color-scheme: dark)").matches ? "dark" : "light";
  }

  function ready() {
    search();
    var toggle = document.querySelector("button.theme");
    if (toggle) {
      var sync = function () { toggle.setAttribute("aria-pressed", current() === "dark" ? "true" : "false"); };
      toggle.hidden = false;
      sync();
      toggle.addEventListener("click", function () {
        var next = current() === "dark" ? "light" : "dark";
        root.setAttribute("data-theme", next);
        try { localStorage.setItem(KEY, next); } catch (e) { /* sin persistencia */ }
        sync();
      });
    }

    if (!navigator.clipboard) return;
    var buttons = document.querySelectorAll("button.copy[data-copy]");
    for (var i = 0; i < buttons.length; i++) {
      (function (btn) {
        var code = document.getElementById(btn.getAttribute("data-copy"));
        if (!code) return;
        var label = btn.textContent;
        btn.hidden = false;
        btn.addEventListener("click", function () {
          navigator.clipboard.writeText(code.textContent).then(function () {
            btn.textContent = btn.getAttribute("data-done") || label;
            setTimeout(function () { btn.textContent = label; }, 2000);
          });
        });
      })(buttons[i]);
    }
  }

  // Buscador del catálogo (debfactory specs/015-site-catalog, research D5):
  // filtra las filas de la tabla en el navegador. Sin este script el
  // formulario no aparece y la lista sigue completa.
  function fold(s) {
    return s.normalize("NFD").replace(/[\u0300-\u036f]/g, "").toLowerCase();
  }

  function search() {
    var form = document.querySelector("form.search");
    var input = form && form.querySelector("input");
    var rows = document.querySelectorAll("table.pkgs tbody tr");
    if (!input || !rows.length || !"".normalize) return;
    var cats = {};
    try { cats = JSON.parse(form.getAttribute("data-cats") || "{}"); } catch (e) { /* sin categorías */ }
    var status = document.querySelector(".search-count");
    var none = document.querySelector(".search-none");
    var text = [];
    for (var i = 0; i < rows.length; i++) {
      var ids = (rows[i].getAttribute("data-q") || "").split(" ");
      var names = [];
      for (var j = 0; j < ids.length; j++) if (cats[ids[j]]) names.push(cats[ids[j]]);
      text.push(fold(rows[i].querySelector("th").textContent) + " " + names.join(" "));
    }
    var timer;
    function run() {
      var words = fold(input.value).split(/\s+/).filter(Boolean);
      var shown = 0;
      for (var i = 0; i < rows.length; i++) {
        var ok = true;
        for (var j = 0; j < words.length && ok; j++) ok = text[i].indexOf(words[j]) >= 0;
        rows[i].hidden = !ok;
        if (ok) shown++;
      }
      none.hidden = shown > 0;
      clearTimeout(timer);
      timer = setTimeout(function () {
        status.textContent = !words.length ? "" : shown === 1 ? form.getAttribute("data-one") :
          shown ? form.getAttribute("data-count").replace("%d", shown) : form.getAttribute("data-none");
      }, 300);
    }
    form.hidden = false;
    form.addEventListener("submit", function (e) { e.preventDefault(); });
    input.addEventListener("input", run);
    input.addEventListener("keydown", function (e) {
      if (e.key === "Escape") { input.value = ""; run(); }
    });
    var q = /[?&]q=([^&]*)/.exec(location.search);
    if (q) {
      try { input.value = decodeURIComponent(q[1].replace(/\+/g, " ")); } catch (e) { /* q mal formada */ }
      run();
    }
  }

  if (document.readyState === "loading") document.addEventListener("DOMContentLoaded", ready);
  else ready();
})();
