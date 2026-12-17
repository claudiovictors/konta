const form = document.querySelector(".auth-form")
const messageBox = document.querySelector(".auth-security-notice")
const submitButton = form?.querySelector('button[type="submit"]');

if (form && submitButton) {
    const defaultLabel = submitButton.innerHTML;

    const showMessage = (message) => {
        if (!messageBox) return;

        messageBox.textContent = message;
        messageBox.style.display = "block";
    };

    const hideMessage = () => {
        if (!messageBox) return;

        messageBox.textContent = "";
        messageBox.style.display = "none";
    };

    const setLoading = (loading) => {
        submitButton.disabled = loading;

        if (loading) {
            submitButton.innerHTML = '<span class="auth-button-spinner" aria-hidden="true"></span><span>A criar conta...</span>';
        } else {
            submitButton.innerHTML = defaultLabel;
        }
    };

    form.addEventListener("submit", (event) => {
        event.preventDefault();

        if (submitButton.disabled) return;
        hideMessage();
        setLoading(true);

        const xhr = new XMLHttpRequest();
        xhr.open("POST", "/register", true);

        xhr.onload = () => {
            setLoading(false);

            if (xhr.status !== 200) {
                showMessage("Ocorreu um erro ao criar a conta. Tente novamente.");
                return;
            }

            try {
                const data = JSON.parse(xhr.responseText);

                if (data.status === "success" && data.redirect) {
                    window.location.assign(data.redirect);
                    return;
                }

                showMessage(data.message || "Não foi possível criar a conta.");
            } catch (error) {
                showMessage("Resposta inválida do servidor.");
            }
        };

        xhr.onerror = () => {
            setLoading(false);
            showMessage("Não foi possível comunicar com o servidor.");
        };

        xhr.send(new FormData(form));
    });
}