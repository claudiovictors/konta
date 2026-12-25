(function () {
    "use strict";

    const form = document.querySelector('.settings-form[action="/users/update"]');
    if (!form) return;

    const submitButton = form.querySelector('button[type="submit"]');
    const defaultLabel = submitButton?.innerHTML;

    // Toggle the submit button loading state.
    const setLoading = (loading) => {
        if (!submitButton) return;

        submitButton.disabled = loading;
        submitButton.innerHTML = loading
            ? '<span class="auth-button-spinner" aria-hidden="true"></span><span>A guardar alterações...</span>'
            : defaultLabel;
    };

    const showError = (message) => {
        setLoading(false);
        window.showToast(message, "danger");
    };

    form.addEventListener("submit", (event) => {
        event.preventDefault();
        setLoading(true);

        const xhr = new XMLHttpRequest();
        xhr.open("POST", form.action, true);
        xhr.setRequestHeader("X-Requested-With", "XMLHttpRequest");

        xhr.onload = () => {
            let data = {};
            try {
                data = JSON.parse(xhr.responseText);
            } catch (error) {
                showError("Não foi possível processar a resposta do servidor.");
                return;
            }

            if (xhr.status !== 200 || data.status !== "success") {
                showError(data.message || "Não foi possível actualizar o perfil. Tente novamente.");
                return;
            }

            window.showToast(data.message || "Perfil actualizado.", "success");
            // Wait so the toast can be read before reloading.
            setTimeout(() => window.location.reload(), 1200);
        };

        xhr.onerror = () => showError("Não foi possível estabelecer ligação ao servidor.");

        xhr.send(new FormData(form));
    });
})();