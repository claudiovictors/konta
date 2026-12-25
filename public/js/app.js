/**
 * Konta - UI Interactions
 * Pure interface interactions only. All business logic and persistence are handled by the Go backend.
 */
(function () {
    "use strict";

    var THEME_STORAGE_KEY = "konta_theme";
    var PRIVACY_STORAGE_KEY = "konta_balance_hidden";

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
            el.textContent = hidden ? "•••••• Kz" : original;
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
                showToast("Notificações marcadas como lidas.");
            });
        }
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
       10. INITIALIZATION
    ========================================= */
    document.addEventListener("DOMContentLoaded", function () {
        initTheme();
        initBalancePrivacy();
        initSidebar();
        initDropdowns();
        initModals();
        initPasswordToggles();
        initTransactionFilters();
        initUIFeedback();
    });
})();
