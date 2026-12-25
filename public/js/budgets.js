(function () {
  "use strict";

  var form = document.getElementById("budget-form");
  if (!form) return;

  function parseMoney(value) {
    var normalized = String(value || "").replace(/\s|\u00a0/g, "").replace("Kz", "");
    if (normalized.includes(",")) {
      normalized = normalized.replace(/\./g, "").replace(",", ".");
    } else if (!/^-?\d+\.\d{1,2}$/.test(normalized)) {
      normalized = normalized.replace(/\./g, "");
    }
    return Number(normalized);
  }
  form.onsubmit = function (event) {
    event.preventDefault();
    var amount = form.elements.amount;
    var category = form.elements.category_id;
    if (!category.value) {
      window.showToast("Seleccione uma categoria.", "danger");
      category.focus();
      return;
    }
    if (!Number.isFinite(parseMoney(amount.value)) || parseMoney(amount.value) <= 0) {
      window.showToast("Introduza um limite válido.", "danger");
      amount.focus();
      return;
    }

    var xhr = new XMLHttpRequest();
    xhr.open("POST", form.action, true);
    xhr.setRequestHeader("X-Requested-With", "XMLHttpRequest");
    xhr.onload = function () {
      var data;
      try { data = JSON.parse(xhr.responseText); } catch (e) {
        window.showToast("Não foi possível processar a resposta.", "danger");
        return;
      }
      if (xhr.status >= 200 && xhr.status < 300 && data.status === "success") {
        window.showToast(data.message || "Orçamento guardado.", "success");
        window.setTimeout(function () { window.location.reload(); }, 350);
        return;
      }
      window.showToast(data.message || "Não foi possível guardar o orçamento.", "danger");
    };
    xhr.onerror = function () { window.showToast("Não foi possível estabelecer ligação.", "danger"); };
    xhr.send(new FormData(form));
  };
})();
