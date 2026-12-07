(() => {
  function visibleOptions(picker) {
    return [...picker.querySelectorAll(".catalog-option:not([hidden])")];
  }

  function close(picker) {
    const input = picker.querySelector("input");
    const list = picker.querySelector(".catalog-options");
    list.hidden = true;
    input.setAttribute("aria-expanded", "false");
    picker.querySelectorAll(".catalog-option.active").forEach((option) => option.classList.remove("active"));
  }

  function filter(picker) {
    const input = picker.querySelector("input");
    const list = picker.querySelector(".catalog-options");
    const query = input.value.trim().toLocaleLowerCase();
    let matches = 0;

    picker.querySelectorAll(".catalog-option").forEach((option) => {
      const match = option.textContent.trim().toLocaleLowerCase().includes(query);
      option.hidden = !match;
      if (match) matches++;
    });

    list.hidden = matches === 0;
    input.setAttribute("aria-expanded", matches > 0 ? "true" : "false");
  }

  function initPicker(picker) {
    if (picker.dataset.dishReady) return;
    picker.dataset.dishReady = "true";
    const input = picker.querySelector("input");

    input.addEventListener("focus", () => filter(picker));
    input.addEventListener("click", () => filter(picker));
    input.addEventListener("input", () => filter(picker));
    input.addEventListener("keydown", (event) => {
      const options = visibleOptions(picker);
      if (event.key === "Escape") {
        close(picker);
        return;
      }
      if (!["ArrowDown", "ArrowUp", "Enter"].includes(event.key)) return;
      if (event.key === "Enter" && options.some((option) => option.classList.contains("active"))) {
        event.preventDefault();
        const option = options.find((item) => item.classList.contains("active"));
        input.value = option.dataset.value;
        input.dispatchEvent(new Event("input", { bubbles: true }));
        close(picker);
        return;
      }
      if (event.key === "Enter" || options.length === 0) return;

      event.preventDefault();
      const current = options.findIndex((option) => option.classList.contains("active"));
      const offset = event.key === "ArrowDown" ? 1 : -1;
      const next = (current + offset + options.length) % options.length;
      options.forEach((option) => option.classList.remove("active"));
      options[next].classList.add("active");
    });

    picker.querySelectorAll(".catalog-option").forEach((option) => {
      option.addEventListener("mousedown", (event) => event.preventDefault());
      option.addEventListener("click", () => {
        input.value = option.dataset.value;
        input.dispatchEvent(new Event("input", { bubbles: true }));
        close(picker);
      });
    });
  }

  function initPickers() {
    document.querySelectorAll("[data-catalog-combobox]").forEach(initPicker);
  }

  initPickers();
  document.addEventListener("htmx:afterSwap", initPickers);
  document.addEventListener("click", (event) => {
    document.querySelectorAll("[data-catalog-combobox]").forEach((picker) => {
      if (!picker.contains(event.target)) close(picker);
    });
  });
})();
