/**
 * Konta - UI Interactions
 * Pure interface interactions only. All business logic and persistence are handled by the Go backend.
 */
(function () {
    "use strict";

    var THEME_STORAGE_KEY = "konta_theme";
    var PRIVACY_STORAGE_KEY = "konta_balance_hidden";
    var CURRENCY_STORAGE_KEY = "konta_currency";

    function initCurrencyDisplay() {
        var currency = document.body.getAttribute("data-currency") || "USD";
        try {
            var stored = window.localStorage.getItem(CURRENCY_STORAGE_KEY);
            if (stored) currency = stored;
        } catch (err) {}
        var symbols = {
            USD: "$", EUR: "€", GBP: "£", BRL: "R$", CAD: "$",
            AUD: "$", JPY: "¥", CNY: "¥", INR: "₹", CHF: "CHF", ZAR: "R", AOA: "Kz"
        };
        var symbol = symbols[currency] || currency;
        if (symbol === "Kz") return;
        document.querySelectorAll("[data-sensitive-value]").forEach(function (el) {
            var original = el.getAttribute("data-sensitive-value");
            if (original) el.setAttribute("data-sensitive-value", original.replace(/\s*Kz\b/g, " " + symbol).trim());
        });
        document.querySelectorAll("[title]").forEach(function (el) {
            var title = el.getAttribute("title");
            if (title && /\bKz\b/.test(title)) el.setAttribute("title", title.replace(/\s*Kz\b/g, " " + symbol));
        });
        var walker = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT);
        var nodes = [];
        while (walker.nextNode()) nodes.push(walker.currentNode);
        nodes.forEach(function (node) {
            if (/\bKz\b/.test(node.nodeValue || "")) {
                node.nodeValue = (node.nodeValue || "").replace(/\s*Kz\b/g, " " + symbol);
            }
        });
    }

    /* =========================================
       1. TOAST NOTIFICATIONS
    ========================================= */
    function showToast(message, variant) {
        var container = document.getElementById("toast-container");
        if (!container || !message) {
            return;
        }

        var variants = {
            success: { label: "Sucesso", icon: "check" },
            danger: { label: "Erro", icon: "error" },
            warning: { label: "Aviso", icon: "warning" },
            info: { label: "Informação", icon: "info" },
            default: { label: "Notificação", icon: "info" }
        };
        var normalizedVariant = variant === "error" ? "danger" : variant;
        normalizedVariant = variants[normalizedVariant] ? normalizedVariant : "default";
        var config = variants[normalizedVariant];

        var toast = document.createElement("div");
        toast.className = "konta-toast konta-toast-" + normalizedVariant;
        toast.setAttribute("role", normalizedVariant === "danger" ? "alert" : "status");
        toast.setAttribute("aria-live", normalizedVariant === "danger" ? "assertive" : "polite");

        var icon = document.createElement("span");
        icon.className = "konta-toast-icon";
        icon.setAttribute("aria-hidden", "true");
        var iconPaths = {
            check: '<path d="M4.5 12.5l4.2 4.2L19.5 6" />',
            error: '<path d="M12 8v4" /><path d="M12 16h.01" /><circle cx="12" cy="12" r="9" />',
            warning: '<path d="M12 9v4" /><path d="M12 17h.01" /><path d="M10.3 4.2L2.6 17.5A2 2 0 0 0 4.3 20h15.4a2 2 0 0 0 1.7-2.5L13.7 4.2a2 2 0 0 0-3.4 0z" />',
            info: '<circle cx="12" cy="12" r="9" /><path d="M12 11v5" /><path d="M12 8h.01" />'
        };
        icon.innerHTML = '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">' + iconPaths[config.icon] + '</svg>';

        var content = document.createElement("div");
        content.className = "konta-toast-content";

        var title = document.createElement("div");
        title.className = "konta-toast-title";
        title.textContent = config.label;

        var text = document.createElement("div");
        text.className = "konta-toast-message";
        text.textContent = message;

        content.appendChild(title);
        content.appendChild(text);

        var closeBtn = document.createElement("button");
        closeBtn.type = "button";
        closeBtn.className = "konta-toast-close";
        closeBtn.setAttribute("aria-label", "Fechar aviso");
        closeBtn.innerHTML = '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><path d="M6 6l12 12M18 6L6 18" /></svg>';
        closeBtn.addEventListener("click", function () {
            toast.classList.add("is-leaving");
            window.setTimeout(function () { toast.remove(); }, 300);
        });

        toast.appendChild(icon);
        toast.appendChild(content);
        toast.appendChild(closeBtn);
        container.appendChild(toast);
        window.requestAnimationFrame(function () {
            toast.classList.add("is-visible");
        });

        window.setTimeout(function () {
            if (toast.parentNode) {
                toast.classList.remove("is-visible");
                toast.classList.add("is-leaving");
                window.setTimeout(function () { toast.remove(); }, 300);
            }
        }, 3400);
    }

    window.showToast = showToast;

    /* =========================================
       2. THEME & DARK MODE PERSISTENCE
    ========================================= */
    function applyTheme(theme) {
        var isDark = theme === "dark";
        document.documentElement.setAttribute("data-theme", isDark ? "dark" : "light");
        document.documentElement.classList.toggle("dark", isDark);

        var choiceButtons = document.querySelectorAll("[data-theme-choice]");
        choiceButtons.forEach(function (btn) {
            var active = btn.getAttribute("data-theme-choice") === (isDark ? "dark" : "light");
            btn.classList.toggle("is-active", active);
            btn.setAttribute("aria-pressed", active ? "true" : "false");
        });
    }

    function initTheme() {
        var savedTheme = "light";
        try {
            savedTheme = window.localStorage.getItem(THEME_STORAGE_KEY) || "light";
        } catch (err) {
            savedTheme = "light";
        }
        applyTheme(savedTheme);

        document.querySelectorAll("[data-theme-toggle]").forEach(function (btn) {
            btn.addEventListener("click", function () {
                var current = document.documentElement.getAttribute("data-theme") === "dark" ? "dark" : "light";
                var next = current === "dark" ? "light" : "dark";
                applyTheme(next);
                try {
                    window.localStorage.setItem(THEME_STORAGE_KEY, next);
                } catch (err) {
                    // Ignore storage restrictions
                }
                showToast(next === "dark" ? "Modo escuro activado." : "Modo claro activado.");
            });
        });

        document.querySelectorAll("[data-theme-choice]").forEach(function (btn) {
            btn.addEventListener("click", function () {
                var next = btn.getAttribute("data-theme-choice") === "dark" ? "dark" : "light";
                applyTheme(next);
                try {
                    window.localStorage.setItem(THEME_STORAGE_KEY, next);
                } catch (err) {
                    // Ignore storage restrictions
                }
                showToast(next === "dark" ? "Tema escuro seleccionado." : "Tema claro seleccionado.");
            });
        });
    }

    /* =========================================
       3. BALANCE PRIVACY TOGGLE
    ========================================= */
    function applyBalanceVisibility(hidden) {
        document.querySelectorAll("[data-sensitive-value]").forEach(function (el) {
            var original = el.getAttribute("data-sensitive-value");
            el.textContent = hidden ? "0,00" : original;
        });

        document.querySelectorAll("[data-balance-toggle]").forEach(function (btn) {
            btn.classList.toggle("is-concealed", hidden);
            btn.setAttribute("aria-pressed", hidden ? "true" : "false");
        });

        var privacySwitch = document.querySelector("[data-privacy-default-switch]");
        if (privacySwitch) {
            privacySwitch.checked = hidden;
        }
    }

    function initBalancePrivacy() {
        var hidden = false;
        try {
            hidden = window.localStorage.getItem(PRIVACY_STORAGE_KEY) === "true";
        } catch (err) {
            hidden = false;
        }
        applyBalanceVisibility(hidden);

        document.querySelectorAll("[data-balance-toggle]").forEach(function (btn) {
            btn.addEventListener("click", function () {
                hidden = !hidden;
                applyBalanceVisibility(hidden);
                try {
                    window.localStorage.setItem(PRIVACY_STORAGE_KEY, hidden ? "true" : "false");
                } catch (err) {
                    // Ignore storage restrictions
                }
            });
        });

        var privacySwitch = document.querySelector("[data-privacy-default-switch]");
        if (privacySwitch) {
            privacySwitch.addEventListener("change", function () {
                hidden = Boolean(privacySwitch.checked);
                applyBalanceVisibility(hidden);
                try {
                    window.localStorage.setItem(PRIVACY_STORAGE_KEY, hidden ? "true" : "false");
                } catch (err) {
                    // Ignore storage restrictions
                }
                showToast(hidden ? "Saldo ocultado por predefinição." : "Saldo visível por predefinição.");
            });
        }
    }

    /* =========================================
       4. MOBILE SIDEBAR DRAWER
    ========================================= */
    function initSidebar() {
        var sidebar = document.getElementById("app-sidebar");
        var backdrop = document.querySelector(".sidebar-backdrop");
        if (!sidebar) {
            return;
        }

        function setSidebarOpen(open) {
            sidebar.classList.toggle("is-open", open);
            if (backdrop) {
                backdrop.classList.toggle("is-open", open);
            }
            document.body.style.overflow = open ? "hidden" : "";
        }

        document.querySelectorAll("[data-sidebar-toggle]").forEach(function (btn) {
            btn.addEventListener("click", function () {
                setSidebarOpen(!sidebar.classList.contains("is-open"));
            });
        });

        document.querySelectorAll("[data-sidebar-close]").forEach(function (btn) {
            btn.addEventListener("click", function () {
                setSidebarOpen(false);
            });
        });

        window.addEventListener("resize", function () {
            if (window.innerWidth > 960 && sidebar.classList.contains("is-open")) {
                setSidebarOpen(false);
            }
        });
    }

    /* =========================================
       5. DROPDOWNS & NOTIFICATIONS
    ========================================= */
    function closeAllDropdowns() {
        document.querySelectorAll(".dropdown-menu.is-open, .mobile-more-sheet.is-open").forEach(function (menu) {
            menu.classList.remove("is-open");
        });
        document.querySelectorAll("[data-dropdown-toggle]").forEach(function (btn) {
            btn.setAttribute("aria-expanded", "false");
        });
    }

    function initDropdowns() {
        document.querySelectorAll("[data-dropdown-toggle]").forEach(function (btn) {
            btn.addEventListener("click", function (event) {
                event.stopPropagation();
                var target = btn.getAttribute("data-dropdown-toggle");
                var menu = document.getElementById(target + "-dropdown");
                if (!menu) {
                    return;
                }
                var wasOpen = menu.classList.contains("is-open");
                closeAllDropdowns();
                if (!wasOpen) {
                    menu.classList.add("is-open");
                    btn.setAttribute("aria-expanded", "true");
                }
            });
        });

        document.addEventListener("click", function (event) {
            if (!event.target.closest(".dropdown") && !event.target.closest(".mobile-more-sheet")) {
                closeAllDropdowns();
            }
        });

        var markReadBtn = document.querySelector("[data-notifications-mark-read]");
        if (markReadBtn) {
            markReadBtn.addEventListener("click", function () {
                document.querySelectorAll(".notification-item.is-unread").forEach(function (item) {
                    item.classList.remove("is-unread");
                });
                var badge = document.getElementById("notification-badge");
                if (badge) {
                    badge.hidden = true;
                }
                try { window.localStorage.setItem("konta_notifications_read", "true"); } catch (err) {}
                showToast("Notificações marcadas como lidas.");
            });
        }

        if (window.localStorage.getItem("konta_notifications_read") === "true") {
            document.querySelectorAll(".notification-item").forEach(function (item) {
                item.classList.remove("is-unread");
            });
            var storedBadge = document.getElementById("notification-badge");
            if (storedBadge) storedBadge.hidden = true;
        }
        document.querySelectorAll(".notification-item").forEach(function (item) {
            item.addEventListener("click", function () {
                item.classList.remove("is-unread");
                var unread = document.querySelectorAll(".notification-item.is-unread").length;
                var badge = document.getElementById("notification-badge");
                if (badge) {
                    badge.textContent = String(unread);
                    badge.hidden = unread === 0;
                }
            });
        });
    }

    /* =========================================
       6. MODALS & TRANSACTION FORM
    ========================================= */
    var activeModal = null;
    var pendingDeleteRow = null;

    function openModal(modalId) {
        var modal = document.getElementById(modalId);
        if (!modal) {
            return;
        }
        closeAllDropdowns();
        modal.hidden = false;
        activeModal = modal;
        document.body.style.overflow = "hidden";

        var focusTarget = modal.querySelector("input:not([type='hidden']), select, button:not(.modal-close-btn)");
        if (focusTarget) {
            window.setTimeout(function () {
                focusTarget.focus();
            }, 30);
        }
    }

    function closeModal() {
        if (!activeModal) {
            return;
        }
        activeModal.hidden = true;
        activeModal = null;
        document.body.style.overflow = "";
    }

    function setTxFormType(type) {
        var hiddenInput = document.getElementById("tx-form-type");
        if (hiddenInput) {
            hiddenInput.value = type;
        }
        document.querySelectorAll("[data-tx-form-type]").forEach(function (btn) {
            var isSelected = btn.getAttribute("data-tx-form-type") === type;
            btn.classList.toggle("is-active", isSelected);
            btn.setAttribute("aria-selected", isSelected ? "true" : "false");
        });

        var categorySelect = document.getElementById("tx-category");
        if (categorySelect) {
            categorySelect.querySelectorAll("optgroup").forEach(function (group) {
                var isSelected = group.getAttribute("data-category-group") === type;
                group.disabled = !isSelected;
                group.querySelectorAll("option").forEach(function (option) {
                    option.disabled = !isSelected;
                });
            });

            var selectedOption = categorySelect.options[categorySelect.selectedIndex];
            var selectedGroup = selectedOption ? selectedOption.parentElement : null;
            if (!selectedOption || selectedGroup.disabled || selectedGroup.getAttribute("data-category-group") !== type) {
                var firstOption = categorySelect.querySelector('optgroup[data-category-group="' + type + '"] option');
                if (firstOption) {
                    categorySelect.value = firstOption.value;
                } else {
                    categorySelect.value = "";
                }
            } else if (selectedOption.disabled) {
                var availableOption = categorySelect.querySelector('optgroup[data-category-group="' + type + '"] option:not([disabled])');
                categorySelect.value = availableOption ? availableOption.value : "";
            }
        }
    }

    function resetTransactionModal() {
        var title = document.getElementById("transaction-modal-title");
        var form = document.getElementById("transaction-form");
        if (title) {
            title.textContent = "Nova Movimentação";
        }
        if (form) {
            form.reset();
        }
        setTxFormType("expense");
    }

    function initModals() {
        document.querySelectorAll("[data-modal-open]").forEach(function (trigger) {
            trigger.addEventListener("click", function () {
                var targetId = trigger.getAttribute("data-modal-open");
                if (targetId === "transaction-modal") {
                    resetTransactionModal();
                }
                openModal(targetId);
            });
        });

        document.querySelectorAll("[data-modal-close]").forEach(function (btn) {
            btn.addEventListener("click", closeModal);
        });

        document.querySelectorAll(".modal-overlay").forEach(function (overlay) {
            overlay.addEventListener("click", function (event) {
                if (event.target === overlay) {
                    closeModal();
                }
            });
        });

        document.querySelectorAll("[data-tx-form-type]").forEach(function (btn) {
            btn.addEventListener("click", function () {
                setTxFormType(btn.getAttribute("data-tx-form-type"));
            });
        });

        document.querySelectorAll("[data-tx-edit]").forEach(function (btn) {
            btn.addEventListener("click", function () {
                var title = document.getElementById("transaction-modal-title");
                var amountInput = document.getElementById("tx-amount");
                var catSelect = document.getElementById("tx-category");
                var descInput = document.getElementById("tx-description");
                var dateInput = document.getElementById("tx-date");
                var accountSelect = document.getElementById("tx-account");

                if (title) {
                    title.textContent = "Editar Movimentação";
                }
                setTxFormType(btn.getAttribute("data-tx-type") || "expense");

                if (amountInput) {
                    amountInput.value = btn.getAttribute("data-tx-amount") || "";
                }
                if (catSelect) {
                    catSelect.value = btn.getAttribute("data-tx-category") || "";
                }
                if (descInput) {
                    descInput.value = btn.getAttribute("data-tx-title") || "";
                }
                if (dateInput && btn.getAttribute("data-tx-date")) {
                    dateInput.value = btn.getAttribute("data-tx-date");
                }
                if (accountSelect && btn.getAttribute("data-tx-account")) {
                    accountSelect.value = btn.getAttribute("data-tx-account");
                }

                openModal("transaction-modal");
            });
        });

        document.querySelectorAll("[data-tx-delete]").forEach(function (btn) {
            btn.addEventListener("click", function () {
                var itemName = btn.getAttribute("data-tx-delete") || "este registo";
                pendingDeleteRow = btn.closest("[data-tx-row]");
                var msgEl = document.getElementById("delete-modal-message");
                if (msgEl) {
                    msgEl.textContent = 'Tem a certeza de que deseja eliminar "' + itemName + '"? Esta acção não pode ser desfeita.';
                }
                openModal("delete-modal");
            });
        });

        var confirmDeleteBtn = document.querySelector("[data-confirm-delete]");
        if (confirmDeleteBtn) {
            confirmDeleteBtn.addEventListener("click", function () {
                if (pendingDeleteRow) {
                    pendingDeleteRow.classList.add("is-hidden");
                    pendingDeleteRow = null;
                    updateTransactionsEmptyState();
                }
                closeModal();
                showToast("Movimentação eliminada.", "success");
            });
        }
    }

    /* =========================================
       7. PASSWORD VISIBILITY TOGGLE
    ========================================= */
    function initPasswordToggles() {
        document.querySelectorAll("[data-password-toggle]").forEach(function (btn) {
            btn.addEventListener("click", function () {
                var wrap = btn.closest(".password-input-wrap");
                var input = wrap ? wrap.querySelector("input") : null;
                if (!input) {
                    return;
                }
                var isPassword = input.type === "password";
                input.type = isPassword ? "text" : "password";
                btn.classList.toggle("is-visible", isPassword);
            });
        });
    }

    /* =========================================
       8. TRANSACTIONS UI FILTERING
    ========================================= */
    function updateTransactionsEmptyState() {
        var rows = Array.prototype.slice.call(document.querySelectorAll("[data-tx-row]"));
        var emptyState = document.getElementById("tx-empty-state");
        var tableWrap = document.querySelector(".table-responsive");
        if (!rows.length || !emptyState) {
            return;
        }

        var visibleCount = rows.filter(function (row) {
            return !row.classList.contains("is-hidden");
        }).length;

        emptyState.hidden = visibleCount > 0;
        if (tableWrap) {
            tableWrap.hidden = visibleCount === 0;
        }
    }

    function initTransactionFilters() {
        var rows = Array.prototype.slice.call(document.querySelectorAll("[data-tx-row]"));
        if (!rows.length) {
            return;
        }

        var searchInput = document.querySelector("[data-tx-filter-search]");
        var categorySelect = document.querySelector("[data-tx-filter-category]");
        var dateInput = document.querySelector("[data-tx-filter-date]");
        var typeButtons = document.querySelectorAll("[data-tx-type-filter]");
        var activeType = "all";

        function applyFilters() {
            var query = searchInput ? searchInput.value.trim().toLowerCase() : "";
            var category = categorySelect ? categorySelect.value : "all";
            var date = dateInput ? dateInput.value : "";

            rows.forEach(function (row) {
                var rowType = row.getAttribute("data-tx-type") || "";
                var rowCat = row.getAttribute("data-tx-category") || "";
                var rowDate = row.getAttribute("data-tx-date") || "";
                var rowText = (row.getAttribute("data-tx-search-text") || row.textContent || "").toLowerCase();

                var matchesType = activeType === "all" || rowType === activeType;
                var matchesCat = category === "all" || rowCat === category;
                var matchesDate = !date || rowDate === date;
                var matchesSearch = !query || rowText.indexOf(query) !== -1;

                row.classList.toggle("is-hidden", !(matchesType && matchesCat && matchesDate && matchesSearch));
            });

            updateTransactionsEmptyState();
        }

        // Pre-populate search from ?q= when redirected from global header search
        try {
            var params = new URLSearchParams(window.location.search);
            var q = params.get("q");
            if (q && searchInput) {
                searchInput.value = q;
            }
        } catch (err) {
            // Ignore URLSearchParams errors
        }

        if (searchInput) {
            searchInput.addEventListener("input", applyFilters);
        }
        if (categorySelect) {
            categorySelect.addEventListener("change", applyFilters);
        }
        if (dateInput) {
            dateInput.addEventListener("change", applyFilters);
        }

        typeButtons.forEach(function (btn) {
            btn.addEventListener("click", function () {
                activeType = btn.getAttribute("data-tx-type-filter") || "all";
                typeButtons.forEach(function (item) {
                    var selected = item === btn;
                    item.classList.toggle("is-active", selected);
                    item.setAttribute("aria-selected", selected ? "true" : "false");
                });
                applyFilters();
            });
        });

        document.querySelectorAll("[data-tx-filter-reset]").forEach(function (btn) {
            btn.addEventListener("click", function () {
                activeType = "all";
                if (searchInput) searchInput.value = "";
                if (categorySelect) categorySelect.value = "all";
                if (dateInput) dateInput.value = "";
                typeButtons.forEach(function (item) {
                    var isAll = item.getAttribute("data-tx-type-filter") === "all";
                    item.classList.toggle("is-active", isAll);
                    item.setAttribute("aria-selected", isAll ? "true" : "false");
                });
                applyFilters();
            });
        });

        applyFilters();
    }

    /* =========================================
       9. UI FORM & CONTROL FEEDBACK
    ========================================= */
    function initUIFeedback() {
        document.querySelectorAll("[data-ui-form]").forEach(function (form) {
            form.addEventListener("submit", function (event) {
                event.preventDefault();
                var kind = form.getAttribute("data-ui-form");

                if (kind === "transaction") {
                    closeModal();
                    showToast("Movimentação registada com sucesso.", "success");
                } else if (kind === "budget") {
                    closeModal();
                    showToast("Orçamento guardado com sucesso.", "success");
                } else if (kind === "profile") {
                    showToast("Perfil actualizado com sucesso.", "success");
                } else if (kind === "password") {
                    form.reset();
                    showToast("Palavra-passe actualizada com sucesso.", "success");
                } else if (kind === "login") {
                    window.location.href = "dashboard.html";
                }
            });
        });

        document.querySelectorAll("[data-ui-switch]").forEach(function (input) {
            input.addEventListener("change", function () {
                var label = input.getAttribute("data-ui-switch") || "Preferência";
                showToast(label + (input.checked ? " activada." : " desactivada."));
            });
        });

        document.querySelectorAll("[data-pref-select], [data-period-filter], [data-report-month]").forEach(function (select) {
            select.addEventListener("change", function () {
                var selectedText = select.options[select.selectedIndex] ? select.options[select.selectedIndex].text : select.value;
                showToast("Visualização actualizada: " + selectedText + ".");
            });
        });

        document.querySelectorAll("[data-toast-trigger]").forEach(function (el) {
            el.addEventListener("click", function (event) {
                event.preventDefault();
                showToast(el.getAttribute("data-toast-trigger"));
            });
        });

        document.addEventListener("keydown", function (event) {
            if (event.key === "Escape") {
                closeModal();
                closeAllDropdowns();
            }
        });
    }

    /* =========================================
   11. SEASONAL GREETING MODAL (NATAL / ANO NOVO)
========================================= */
var SEASONAL_STORAGE_PREFIX = "konta_seasonal_greeting_";

function getCurrentSeason() {
    var now = new Date();
    var year = now.getFullYear();
    var month = now.getMonth(); // 0 = Janeiro, 11 = Dezembro
    var day = now.getDate();

    // Permite pré-visualizar via URL (?festa=natal ou ?festa=anonovo)
    var preview = null;
    try {
        var params = new URLSearchParams(window.location.search);
        preview = params.get("festa");
    } catch (err) {
        preview = null;
    }

    if (preview === "natal") {
        return { id: "natal", year: year, isPreview: true };
    }
    if (preview === "anonovo") {
        return { id: "anonovo", year: month === 11 ? year + 1 : year, isPreview: true };
    }

    // Natal: 15 a 26 de Dezembro
    if (month === 11 && day >= 15 && day <= 26) {
        return { id: "natal", year: year, isPreview: false };
    }

    // Ano Novo: 27 de Dezembro a 7 de Janeiro
    if ((month === 11 && day >= 27) || (month === 0 && day <= 7)) {
        return { id: "anonovo", year: month === 11 ? year + 1 : year, isPreview: false };
    }

    return null;
}

function getSeasonConfig(season) {
    if (season.id === "natal") {
        return {
            cardClass: "is-christmas",
            particleClass: "is-snow",
            bannerSrc: "/images/natal-banner.jpg",
            bannerAlt: "Banner festivo de Natal com ramos dourados e flocos de neve",
            kicker: "Boas Festas · Dezembro " + season.year,
            title: "Feliz Natal!",
            message: "A equipa Konta deseja-lhe um Natal repleto de paz, saúde e momentos felizes junto de quem mais ama — e umas finanças tranquilas nesta época.",
            ctaLabel: "Obrigado, Boas Festas",
            logoHtml: '<img src="/images/logo-natal.svg" alt="Konta Natal">'
        };
    }

    return {
        cardClass: "is-new-year",
        particleClass: "is-confetti",
        bannerSrc: "/images/ano-novo-banner.jpg",
        bannerAlt: "Banner festivo de Ano Novo com fogos de artifício dourados",
        kicker: "Novo Ciclo · " + season.year,
        title: "Feliz Ano Novo " + season.year + "!",
        message: "Que " + season.year + " traga novas conquistas, saúde e mais tranquilidade financeira. Conte com a Konta para acompanhar cada meta deste novo ano.",
        ctaLabel: "Começar " + season.year,
        logoHtml: '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 64 64" fill="none" aria-hidden="true">' +
            '<path d="M32 3C15.984 3 3 15.984 3 32s12.984 29 29 29 29-12.984 29-29S48.016 3 32 3Z" fill="#009B65"/>' +
            '<path d="M44.5 12.5C36 22 25.5 31.5 12 38.5c2.2 8.2 9.8 14.2 19.1 14.2 11 0 19.9-8.9 19.9-19.9 0-8.7-2.8-15.5-6.5-20.3Z" fill="#fff"/>' +
            '<path d="M18 35.5 29 45l20-27" stroke="#009B65" stroke-width="5" stroke-linecap="round" stroke-linejoin="round"/>' +
            '</svg>'
    };
}

function applyFestiveBrandLogo(season) {
    if (season.id === "natal") {
        document.querySelectorAll(".brand-logo, .auth-logo").forEach(function (logo) {
            logo.src = "/images/logo-natal.svg";
        });
        document.querySelectorAll('link[rel="icon"]').forEach(function (icon) {
            icon.href = "/images/logo-natal.svg";
        });
    }

    if (document.body.classList.contains("auth-body")) {
        document.body.style.background = "#ffffff";
        document.body.style.backgroundImage = "none";
    }
}

function buildSeasonalParticles(container, type) {
    var count = type === "is-snow" ? 26 : 30;
    var confettiColors = ["#F5C563", "#FFFFFF", "#1FA371", "#FDE68A", "#6EE7B7"];

    for (var i = 0; i < count; i += 1) {
        var particle = document.createElement("span");
        particle.className = "seasonal-particle " + type;

        var left = (Math.random() * 100).toFixed(2) + "%";
        var size = (type === "is-snow" ? 4 + Math.random() * 6 : 6 + Math.random() * 6).toFixed(1) + "px";
        var duration = (5 + Math.random() * 4.8).toFixed(2) + "s";
        var delay = (Math.random() * 4.5).toFixed(2) + "s";
        var drift = (Math.round((Math.random() - 0.5) * 90)) + "px";

        particle.style.setProperty("--p-left", left);
        particle.style.setProperty("--p-size", size);
        particle.style.setProperty("--p-duration", duration);
        particle.style.setProperty("--p-delay", delay);
        particle.style.setProperty("--p-drift", drift);

        if (type === "is-confetti") {
            particle.style.setProperty("--p-color", confettiColors[i % confettiColors.length]);
            particle.style.setProperty("--p-spin", (360 + Math.round(Math.random() * 540)) + "deg");
        }

        container.appendChild(particle);
    }
}

function initSeasonalGreeting() {
    var season = getCurrentSeason();
    if (!season) {
        return;
    }

    // Aplica a logo com gorro de Papai Noel na época de Natal
    applyFestiveBrandLogo(season);

    var storageKey = SEASONAL_STORAGE_PREFIX + season.year + "_" + season.id;
    if (!season.isPreview) {
        try {
            if (window.localStorage.getItem(storageKey) === "seen") {
                return;
            }
        } catch (err) {
            // Ignora bloqueios de armazenamento
        }
    }

    var cfg = getSeasonConfig(season);

    var overlay = document.createElement("div");
    overlay.className = "seasonal-overlay";
    overlay.id = "seasonal-greeting-modal";
    overlay.setAttribute("role", "dialog");
    overlay.setAttribute("aria-modal", "true");
    overlay.setAttribute("aria-labelledby", "seasonal-greeting-title");
    overlay.hidden = true;

    var particles = document.createElement("div");
    particles.className = "seasonal-particles";
    particles.setAttribute("aria-hidden", "true");
    buildSeasonalParticles(particles, cfg.particleClass);

    var card = document.createElement("div");
    card.className = "seasonal-card " + cfg.cardClass;
    card.innerHTML =
        '<div class="seasonal-hero">' +
            '<img class="seasonal-banner-img" src="' + cfg.bannerSrc + '" alt="' + cfg.bannerAlt + '">' +
            '<div class="seasonal-hero-scrim" aria-hidden="true"></div>' +
            '<button type="button" class="seasonal-close-btn" data-seasonal-close aria-label="Fechar mensagem">' +
                '<svg class="icon icon-sm" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round">' +
                    '<path d="M18 6 6 18"></path>' +
                    '<path d="m6 6 12 12"></path>' +
                '</svg>' +
            '</button>' +
        '</div>' +
        '<div class="seasonal-body">' +
            '<div class="seasonal-logo-wrap">' + cfg.logoHtml + '</div>' +
            '<p class="seasonal-kicker">' + cfg.kicker + '</p>' +
            '<h2 class="seasonal-title" id="seasonal-greeting-title">' + cfg.title + '</h2>' +
            '<p class="seasonal-message">' + cfg.message + '</p>' +
            '<div class="seasonal-actions">' +
                '<button type="button" class="btn btn-primary" data-seasonal-close>' + cfg.ctaLabel + '</button>' +
            '</div>' +
        '</div>';

    overlay.appendChild(particles);
    overlay.appendChild(card);
    document.body.appendChild(overlay);

    function dismissSeasonalModal() {
        if (overlay.hidden) {
            return;
        }
        overlay.hidden = true;
        document.body.style.overflow = "";
        if (!season.isPreview) {
            try {
                window.localStorage.setItem(storageKey, "seen");
            } catch (err) {
                // Ignora bloqueios de armazenamento
            }
        }
        document.removeEventListener("keydown", onSeasonalKeyDown);
    }

    function onSeasonalKeyDown(event) {
        if (event.key === "Escape") {
            dismissSeasonalModal();
        }
    }

    overlay.querySelectorAll("[data-seasonal-close]").forEach(function (btn) {
        btn.addEventListener("click", dismissSeasonalModal);
    });

    overlay.addEventListener("click", function (event) {
        if (event.target === overlay || event.target === particles) {
            dismissSeasonalModal();
        }
    });

    window.setTimeout(function () {
        overlay.hidden = false;
        document.body.style.overflow = "hidden";
        document.addEventListener("keydown", onSeasonalKeyDown);
        var primaryBtn = overlay.querySelector(".seasonal-actions .btn-primary");
        if (primaryBtn) {
            primaryBtn.focus();
        }
    }, 450);
}

    /* =========================================
       10. INITIALIZATION
    ========================================= */
    document.addEventListener("DOMContentLoaded", function () {
        initTheme();
        initCurrencyDisplay();
        initBalancePrivacy();
        initSidebar();
        initDropdowns();
        initModals();
        initSeasonalGreeting();
        initPasswordToggles();
        initTransactionFilters();
        initUIFeedback();
    });
})();
