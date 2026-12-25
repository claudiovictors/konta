const formTransition = document.querySelector("#transaction-form");

if (formTransition) {
  formTransition.addEventListener("submit", (event) => {
    event.preventDefault();

    const amountInput = formTransition.elements.amount;
    const categoryInput = formTransition.elements.category;
    const dateInput = formTransition.elements.date;
    const accountInput = formTransition.elements.account_id;
    const typeInput = formTransition.elements.type;
    const submitButton = formTransition.querySelector('button[type="submit"]');

    const rawAmount = amountInput.value.trim();
    const amount = parseTransactionAmount(rawAmount);
    if (!rawAmount || !Number.isFinite(amount) || amount <= 0) {
      window.showToast("Introduza um valor válido.", "danger");
      amountInput.focus();
      return;
    }
    if (!categoryInput.value) {
      window.showToast("Seleccione uma categoria.", "danger");
      categoryInput.focus();
      return;
    }
    const selectedCategoryGroup = categoryInput.options[categoryInput.selectedIndex]?.closest("optgroup");
    if (!selectedCategoryGroup || selectedCategoryGroup.disabled ||
      selectedCategoryGroup.getAttribute("data-category-group") !== typeInput.value) {
      window.showToast("Seleccione uma categoria correspondente ao tipo.", "danger");
      categoryInput.focus();
      return;
    }
    if (!dateInput.value) {
      window.showToast("Seleccione a data da movimentação.", "danger");
      dateInput.focus();
      return;
    }
    if (!accountInput.value) {
      window.showToast("Seleccione uma conta.", "danger");
      accountInput.focus();
      return;
    }
    if (!["expense", "income"].includes(typeInput.value)) {
      window.showToast("Seleccione o tipo de movimentação.", "danger");
      return;
    }

    if (submitButton) {
      submitButton.disabled = true;
      submitButton.textContent = "A guardar...";
    }

    const xhr = new XMLHttpRequest();
    xhr.open("POST", formTransition.action, true);
    xhr.setRequestHeader("X-Requested-With", "XMLHttpRequest");

    xhr.onload = () => {
      if (submitButton) {
        submitButton.disabled = false;
        submitButton.textContent = "Guardar";
      }

      let data;
      try {
        data = JSON.parse(xhr.responseText);
      } catch (error) {
        window.showToast("Não foi possível processar a resposta do servidor.", "danger");
        return;
      }

      if (xhr.status >= 200 && xhr.status < 300 && data.status === "success") {
        window.showToast(data.message || "Movimentação registada com sucesso.", "success");
        formTransition.reset();
        const expenseButton = formTransition.querySelector('[data-tx-form-type="expense"]');
        if (expenseButton) expenseButton.click();
        const closeButton = document.querySelector("#transaction-modal [data-modal-close]");
        if (closeButton) closeButton.click();
        window.setTimeout(function () {
          window.location.reload();
        }, 350);
        return;
      }

      window.showToast(data.message || "Não foi possível guardar a movimentação.", "danger");
    };

    xhr.onerror = () => {
      if (submitButton) {
        submitButton.disabled = false;
        submitButton.textContent = "Guardar";
      }
      window.showToast("Não foi possível estabelecer ligação ao servidor.", "danger");
    };

    xhr.send(new FormData(formTransition));
  });
}

function parseTransactionAmount(value) {
  let normalized = value.replace(/\s|\u00a0/g, "");
  if (normalized.includes(",")) {
    normalized = normalized.replace(/\./g, "").replace(",", ".");
  } else if (!/^-?\d+\.\d{1,2}$/.test(normalized)) {
    normalized = normalized.replace(/\./g, "");
  }
  return Number(normalized);
}
