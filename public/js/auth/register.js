const form = document.querySelector(".auth-form");
const messageBox = document.querySelector(".auth-security-notice");
const submitButton = form?.querySelector('button[type="submit"]');

if (form && submitButton) {
    const defaultLabel = submitButton.innerHTML;

    // Display a feedback message to the user.
    const showMessage = (message) => {
        if (!messageBox) return;

        messageBox.textContent = message;
        messageBox.style.display = "block";
    };

    // Clear the current feedback message.
    const hideMessage = () => {
        if (!messageBox) return;

        messageBox.textContent = "";
        messageBox.style.display = "none";
    };

    // Toggle the submit button loading state.
    const setLoading = (loading) => {
        submitButton.disabled = loading;

        if (loading) {
            submitButton.innerHTML = `
                <span class="auth-button-spinner" aria-hidden="true"></span>
                <span>A criar conta...</span>
            `;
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
                showMessage("Não foi possível criar a sua conta. Tente novamente.");
                return;
            }

            try {
                const data = JSON.parse(xhr.responseText);

                if (data.status === "success" && data.redirect) {
                    window.location.assign(data.redirect);
                    return;
                }

                showMessage(data.message || "Não foi possível criar a sua conta.");
            } catch (error) {
                showMessage("Não foi possível processar a resposta do servidor.");
            }
        };

        xhr.onerror = () => {
            setLoading(false);
            showMessage("Não foi possível estabelecer ligação ao servidor.");
        };

        xhr.send(new FormData(form));
    });
}