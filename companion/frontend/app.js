(function () {
  "use strict";

  const commandInput = document.getElementById("command-input");
  const flattenBtn = document.getElementById("flatten-btn");
  const resultOutput = document.getElementById("result-output");
  const copyBtn = document.getElementById("copy-btn");
  const alwaysOnTopCheckbox = document.getElementById("always-on-top");
  const errorText = document.getElementById("error-text");

  function formatError(err) {
    if (typeof err === "string") {
      return err;
    }
    if (err && typeof err.message === "string") {
      return err.message;
    }
    return String(err);
  }

  function clearError() {
    errorText.textContent = "";
  }

  function showError(message) {
    errorText.textContent = message;
  }

  async function copyText(text) {
    try {
      await window.go.main.App.Copy(text);
      clearError();
    } catch (err) {
      showError("Could not copy: " + formatError(err));
    }
  }

  async function runFlatten() {
    let flattened;
    try {
      flattened = await window.go.main.App.Flatten(commandInput.value);
    } catch (err) {
      showError(formatError(err));
      return;
    }

    resultOutput.value = flattened;
    clearError();
    await copyText(flattened);
  }

  flattenBtn.addEventListener("click", function () {
    runFlatten();
  });

  commandInput.addEventListener("keydown", function (event) {
    if ((event.ctrlKey || event.metaKey) && event.key === "Enter") {
      event.preventDefault();
      runFlatten();
    }
  });

  copyBtn.addEventListener("click", function () {
    const text = resultOutput.value;
    if (!text) {
      return;
    }
    copyText(text);
  });

  alwaysOnTopCheckbox.addEventListener("change", function () {
    window.go.main.App.SetAlwaysOnTop(alwaysOnTopCheckbox.checked);
  });
})();
