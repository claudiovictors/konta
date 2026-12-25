(function () {
  "use strict";

  function initAccountFilters() {
    const tabs = Array.from(document.querySelectorAll("[data-account-type-filter]"));
    const search = document.querySelector("[data-account-filter-search]");
    const cards = Array.from(document.querySelectorAll("[data-account-card]"));
    if (!tabs.length || !cards.length) {
      return;
    }

    let activeType = "all";
    const grid = document.querySelector(".accounts-grid");
    let emptyState = document.getElementById("accounts-empty-state");

    if (!emptyState && grid) {
      emptyState = document.createElement("article");
      emptyState.id = "accounts-empty-state";
      emptyState.className = "card budget-card budget-card-empty";
      emptyState.hidden = true;
      emptyState.innerHTML =
        '<div class="empty-state">' +
        '<h2 class="empty-state-title">Nenhuma conta encontrada</h2>' +
        '<p class="empty-state-text">Não existem contas que correspondam à pesquisa ou filtro seleccionado.</p>' +
        '<button type="button" class="btn btn-secondary" data-account-filter-reset>Limpar filtros</button>' +
        '</div>';
      grid.appendChild(emptyState);
    }

    function applyFilters() {
      const query = search ? search.value.trim().toLowerCase() : "";
      let visibleCount = 0;

      cards.forEach(function (card) {
        const type = card.getAttribute("data-account-type") || "";
        const text = (card.getAttribute("data-account-search") || card.textContent || "").toLowerCase();
        const matchesType = activeType === "all" || type === activeType;
        const matchesSearch = !query || text.includes(query);
        const visible = matchesType && matchesSearch;
        card.hidden = !visible;
        if (visible) visibleCount++;
      });

      if (emptyState) emptyState.hidden = visibleCount !== 0;
    }

    tabs.forEach(function (tab) {
      tab.addEventListener("click", function () {
        activeType = tab.getAttribute("data-account-type-filter") || "all";
        tabs.forEach(function (item) {
          const selected = item === tab;
          item.classList.toggle("is-active", selected);
          item.setAttribute("aria-selected", selected ? "true" : "false");
        });
        applyFilters();
      });
    });

    if (search) search.addEventListener("input", applyFilters);

    document.addEventListener("click", function (event) {
      const reset = event.target.closest("[data-account-filter-reset]");
      if (!reset) return;
      activeType = "all";
      if (search) search.value = "";
      tabs.forEach(function (tab) {
        const selected = tab.getAttribute("data-account-type-filter") === "all";
        tab.classList.toggle("is-active", selected);
        tab.setAttribute("aria-selected", selected ? "true" : "false");
      });
      applyFilters();
    });

    applyFilters();
  }

  function parseMoney(value) {
    let normalized = String(value || "").replace(/\s|\u00a0/g, "");
    if (normalized.includes(",")) {
      normalized = normalized.replace(/\./g, "").replace(",", ".");
    } else if (!/^-?\d+\.\d{1,2}$/.test(normalized)) {
      normalized = normalized.replace(/\./g, "");
    }
    return Number(normalized);
  }

  function submitForm(form, onSuccess) {
    const submitBtn = form.querySelector('button[type="submit"]');
    const originalText = submitBtn ? submitBtn.textContent : "";

    if (submitBtn) {
      submitBtn.disabled = true;
      submitBtn.textContent = "A guardar...";
    }

    const xhr = new XMLHttpRequest();
    xhr.open("POST", form.action, true);
    xhr.setRequestHeader("X-Requested-With", "XMLHttpRequest");

    xhr.onload = function () {
      if (submitBtn) {
        submitBtn.disabled = false;
        submitBtn.textContent = originalText;
      }

      let data;
      try {
        data = JSON.parse(xhr.responseText);
      } catch (err) {
        window.showToast("Não foi possível processar a resposta do servidor.", "danger");
        return;
      }

      if (xhr.status >= 200 && xhr.status < 300 && data.status === "success") {
        window.showToast(data.message || "Operação concluída com sucesso.", "success");
        if (typeof onSuccess === "function") {
          onSuccess(data);
        }
        return;
      }

      window.showToast(data.message || "Ocorreu um erro ao guardar.", "danger");
    };

    xhr.onerror = function () {
      if (submitBtn) {
        submitBtn.disabled = false;
        submitBtn.textContent = originalText;
      }
      window.showToast("Não foi possível estabelecer ligação ao servidor.", "danger");
    };

    xhr.send(new FormData(form));
  }

  // Preenche o modal de ajuste de saldo inicial quando clicado
  document.querySelectorAll('[data-modal-open="adjust-account-modal"]').forEach(function (btn) {
    btn.addEventListener("click", function () {
      const idInput = document.getElementById("adjust-account-id");
      const openingInput = document.getElementById("adjust-opening");
      if (idInput) {
        idInput.value = btn.getAttribute("data-account-id") || "";
      }
      if (openingInput) {
        openingInput.value = btn.getAttribute("data-opening-balance") || "";
      }
    });
  });

  // Criar nova conta
  const accountForm = document.getElementById("account-form");
  if (accountForm) {
    accountForm.addEventListener("submit", function (event) {
      event.preventDefault();

      const nameInput = accountForm.elements.name;
      const openingInput = accountForm.elements.opening_balance;

      if (!nameInput.value.trim()) {
        window.showToast("Informe o nome da conta.", "danger");
        nameInput.focus();
        return;
      }

      const opening = parseMoney(openingInput.value);
      if (!Number.isFinite(opening)) {
        window.showToast("Introduza um saldo inicial válido.", "danger");
        openingInput.focus();
        return;
      }

      submitForm(accountForm, function () {
        accountForm.reset();
        const closeBtn = document.querySelector("#account-modal [data-modal-close]");
        if (closeBtn) closeBtn.click();
        window.location.reload();
      });
    });
  }

  // Ajustar saldo inicial
  const adjustForm = document.getElementById("adjust-account-form");
  if (adjustForm) {
    adjustForm.addEventListener("submit", function (event) {
      event.preventDefault();

      const openingInput = adjustForm.elements.opening_balance;
      const opening = parseMoney(openingInput.value);
      if (!Number.isFinite(opening)) {
        window.showToast("Introduza um saldo inicial válido.", "danger");
        openingInput.focus();
        return;
      }

      submitForm(adjustForm, function () {
        const closeBtn = document.querySelector("#adjust-account-modal [data-modal-close]");
        if (closeBtn) closeBtn.click();
        window.location.reload();
      });
    });
  }

  document.querySelectorAll(".account-toggle-form").forEach(function (form) {
    form.addEventListener("submit", function (event) {
      event.preventDefault();
      submitForm(form, function () {
        window.location.reload();
      });
    });
  });

  initAccountFilters();
})();
