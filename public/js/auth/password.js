document.querySelectorAll("[data-password-toggle]").forEach((button) => {
    const input = button.parentElement.querySelector("input");

    if (!input) return;

    // Toggle password visibility.
    button.addEventListener("click", () => {
        const isVisible = input.type === "text";

        input.type = isVisible ? "password" : "text";

        button.setAttribute(
            "aria-label",
            isVisible ? "Mostrar palavra-passe" : "Ocultar palavra-passe"
        );

        button.setAttribute("aria-pressed", String(!isVisible));

        // Keep the input focused after toggling visibility.
        input.focus();
    });
});