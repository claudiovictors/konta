(function () {
  "use strict";

  function postForm(url, formData) {
    return fetch(url, {
      method: "POST",
      body: formData,
      headers: { "X-Requested-With": "XMLHttpRequest" },
    }).then(function (response) {
      return response
        .json()
        .catch(function () {
          return {};
        })
        .then(function (data) {
          if (!response.ok)
            throw new Error(
              data.message || "Não foi possível concluir a operação.",
            );
          return data;
        });
    });
  }

  var currency = document.getElementById("pref-currency");
  var language = document.getElementById("pref-language");
  var dateFormat = document.getElementById("pref-date-format");
  var inAppNotifications = document.getElementById("in-app-notifications");
  var emailNotifications = document.getElementById("email-notifications");

  function inferLocale() {
    var locale = navigator.language || "en";
    var region = "";
    try {
      region = new Intl.Locale(locale).maximize().region || "";
    } catch (e) {}
    var currencies = {
      US: "USD",
      GB: "GBP",
      IE: "EUR",
      FR: "EUR",
      DE: "EUR",
      ES: "EUR",
      PT: "EUR",
      IT: "EUR",
      BR: "BRL",
      CA: "CAD",
      AU: "AUD",
      JP: "JPY",
      CN: "CNY",
      IN: "INR",
      CH: "CHF",
      ZA: "ZAR",
      AO: "AOA",
    };
    var languageCode = (locale.split("-")[0] || "en").toLowerCase();
    if (!["pt", "en", "es", "fr"].includes(languageCode)) languageCode = "en";
    return {
      currency: currencies[region] || "USD",
      language: languageCode,
      dateFormat: region === "US" ? "MM/DD/YYYY" : "DD/MM/YYYY",
    };
  }

  function savePreferences() {
    var formData = new FormData();
    formData.set("currency", currency.value);
    formData.set("language", language.value);
    formData.set("date_format", dateFormat.value);
    formData.set(
      "in_app_notifications",
      inAppNotifications && inAppNotifications.checked ? "1" : "0",
    );
    formData.set(
      "email_notifications",
      emailNotifications && emailNotifications.checked ? "1" : "0",
    );
    postForm("/settings/preferences", formData)
      .then(function (data) {
        window.showToast(
          data.message || "Preferências actualizadas.",
          "success",
        );
      })
      .catch(function (error) {
        window.showToast(error.message, "danger");
      });
  }

  var onboardingKey = "konta_locale_onboarding_done";
  if (!localStorage.getItem(onboardingKey)) {
    var inferred = inferLocale();
    if (
      currency &&
      [...currency.options].some(function (option) {
        return option.value === inferred.currency;
      })
    )
      currency.value = inferred.currency;
    if (
      language &&
      [...language.options].some(function (option) {
        return option.value === inferred.language;
      })
    )
      language.value = inferred.language;
    if (dateFormat) dateFormat.value = inferred.dateFormat;
    localStorage.setItem(onboardingKey, "true");
    savePreferences();
  } else {
    if (currency)
      currency.value =
        currency.getAttribute("data-default-currency") || currency.value;
    if (language)
      language.value =
        language.getAttribute("data-default-language") || language.value;
    if (dateFormat)
      dateFormat.value =
        dateFormat.getAttribute("data-default-date-format") || dateFormat.value;
  }

  [currency, language, dateFormat].forEach(function (select) {
    if (select) select.addEventListener("change", savePreferences);
  });
  [inAppNotifications, emailNotifications].forEach(function (toggle) {
    if (toggle) toggle.addEventListener("change", savePreferences);
  });

  [currency, language, dateFormat].forEach(function (select) {
    if (select)
      select.addEventListener("change", function () {
        if (currency) {
          try {
            localStorage.setItem("konta_currency", currency.value);
          } catch (e) {}
        }
      });
  });
  if (currency) {
    try {
      localStorage.setItem("konta_currency", currency.value);
    } catch (e) {}
  }

  var avatarInput = document.getElementById("avatar");
  if (avatarInput) {
    avatarInput.addEventListener("change", function () {
      var file = avatarInput.files && avatarInput.files[0];
      var preview = document.querySelector(".settings-avatar-edit img");
      if (!file || !preview) return;

      if (!/^image\//.test(file.type)) {
        window.showToast("Seleccione um ficheiro de imagem válido.", "danger");
        avatarInput.value = "";
        return;
      }

      if (file.size === 0) {
        window.showToast(
          "Não foi possível aceder à imagem. Escolha-a directamente da pasta.",
          "danger",
        );
        avatarInput.value = "";
        return;
      }

      var reader = new FileReader();
      reader.onload = function () {
        preview.src = reader.result;
      };
      reader.onerror = function () {
        window.showToast("Não foi possível ler o ficheiro.", "danger");
      };
      reader.readAsDataURL(file);
    });
  }

  var passwordForm = document.getElementById("password-settings-form");
  if (passwordForm) {
    passwordForm.addEventListener("submit", function (event) {
      event.preventDefault();
      postForm(passwordForm.action, new FormData(passwordForm))
        .then(function (data) {
          window.showToast(
            data.message || "Palavra-passe actualizada.",
            "success",
          );
          passwordForm.reset();
        })
        .catch(function (error) {
          window.showToast(error.message, "danger");
        });
    });
  }
})();
