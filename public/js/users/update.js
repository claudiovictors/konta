const form = document.querySelector(".settings-form");

if (form) {
    form.addEventListener("submit", (event) => {
        event.preventDefault();

        const xhr = new XMLHttpRequest();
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

        setLoading(true);

        xhr.open("POST", "/users/update", true);

        xhr.onload = () => {
            setLoading(false);

            if (xhr.status !== 200) {
                window.alert("Não foi possível actualizar o perfil. Tente novamente.");
                return;
            }

            try {
                const data = JSON.parse(xhr.responseText);

                if (data.status === "success") {
                    window.location.reload();
                    return;
                }

                window.alert(data.message || "Não foi possível guardar as alterações.");
            } catch (error) {
                window.alert("Não foi possível processar a resposta do servidor.");
            }
        };

        xhr.onerror = () => {
            setLoading(false);
            window.alert("Não foi possível estabelecer ligação ao servidor.");
        };

        xhr.send(new FormData(form));
    });
}