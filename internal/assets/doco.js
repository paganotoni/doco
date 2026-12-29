// Doco JS functionality
const $ = (selector) => document.querySelector(selector);

const element = (tag, props = {}) => Object.assign(document.createElement(tag), props);

function copy(text, button) {
  const label = button.dataset.label || button.textContent;
  button.dataset.label = label;

  const done = (message) => {
    button.textContent = message;
    setTimeout(() => (button.textContent = label), 1500);
  };

  if (!navigator.clipboard) return done("Copy failed");
  navigator.clipboard.writeText(text).then(
    () => done("Copied"),
    () => done("Copy failed"),
  );
}

let doco = {
  formatCode() {
    document.querySelectorAll("#htmlcontainer pre").forEach((pre) => {
      const code = pre.querySelector("code") || pre;
      const lang = (code.className.match(/language-([\w+-]+)/) || [])[1] || "";
      // Shell prompts are not part of the command being copied
      const text = code.textContent.replace(/^\$ +/gm, "");

      if (window.hljs && lang && hljs.getLanguage(lang)) hljs.highlightElement(code);

      const box = element("div", { className: "code" });
      const button = element("button", { type: "button", textContent: "Copy" });
      button.setAttribute("aria-live", "polite");
      button.addEventListener("click", () => copy(text, button));

      pre.replaceWith(box);
      box.append(element("span", { className: "lang", textContent: lang }), button, pre);
    });
  },

  replaceYear() {
    // Replacing the $YEAR element with the current year
    const notice = $("#copy");
    notice.textContent = notice.textContent.replace("$YEAR", new Date().getFullYear());
  },

  setupCopyPage() {
    const button = $("#copy-page");
    if (!button) return;

    const source = $("#page-source").content.textContent;
    button.addEventListener("click", () => copy(source, button));
  },

  setupTheme() {
    const button = $("#theme-button");
    const isDark = () => {
      const root = document.documentElement;
      return root.dataset.theme
        ? root.dataset.theme === "dark"
        : matchMedia("(prefers-color-scheme: dark)").matches;
    };
    const sync = () => button.setAttribute("aria-pressed", String(isDark()));

    sync();
    button.addEventListener("click", () => {
      document.documentElement.dataset.theme = isDark() ? "light" : "dark";
      sync();
      try {
        localStorage.setItem("doco-theme", document.documentElement.dataset.theme);
      } catch (e) {}
    });
  },

  // "On this page", built from the second and third level headings
  setupTOC() {
    const lists = document.querySelectorAll(".toc");
    if (lists.length === 0) return;

    const headings = [...document.querySelectorAll("#htmlcontainer :is(h2, h3)")].filter((h) => h.id);
    if (headings.length === 0) {
      $(".subbar").classList.add("no-toc");
      $("#toc-button").hidden = true;
      return;
    }

    lists.forEach((list) => {
      list.append(element("strong", { textContent: "On this page" }));
      headings.forEach((heading) => {
        const title = heading.cloneNode(true);
        title.querySelectorAll(".heading-anchor").forEach((a) => a.remove());

        list.append(
          element("a", {
            href: "#" + heading.id,
            className: "d" + heading.tagName[1],
            textContent: title.textContent.trim(),
          }),
        );
      });
    });

    const mark = () => {
      let current = headings[0];
      headings.forEach((h) => {
        if (h.getBoundingClientRect().top < 130) current = h;
      });

      document.querySelectorAll(".toc a").forEach((a) => {
        a.classList.toggle("on", a.getAttribute("href") === "#" + current.id);
      });
    };

    addEventListener("scroll", mark, { passive: true });
    mark();

    const button = $("#toc-button");
    const panel = $("#toc-list");
    const open = (value) => {
      panel.hidden = !value;
      button.setAttribute("aria-expanded", value);
    };

    button.addEventListener("click", () => open(panel.hidden));
    panel.addEventListener("click", (e) => e.target.closest("a") && open(false));
    addEventListener("keydown", (e) => {
      if (e.key === "Escape" && !panel.hidden) {
        const restore = panel.contains(document.activeElement);
        open(false);
        if (restore) button.focus();
      }
    });
  },

  setupMobileMenu() {
    const side = $("#sidebar");
    const button = $("#menu-button");
    const open = (value) => {
      side.classList.toggle("open", value);
      button.setAttribute("aria-expanded", value);
    };

    button.addEventListener("click", (e) => {
      e.stopPropagation();
      open(!side.classList.contains("open"));
    });
    document.addEventListener("click", (e) => !side.contains(e.target) && open(false));
    addEventListener("keydown", (e) => {
      if (e.key === "Escape" && side.classList.contains("open")) {
        const restore = side.contains(document.activeElement);
        open(false);
        if (restore) button.focus();
      }
    });
  },

  setupImages() {
    const zoom = $("#zoom");
    zoom.addEventListener("click", () => zoom.close());

    document.querySelectorAll("#htmlcontainer img").forEach((image) => {
      image.addEventListener("click", () => {
        const preview = zoom.querySelector("img");
        preview.src = image.src;
        preview.alt = image.alt || "";
        zoom.showModal();
      });
    });
  },

  search: {
    pages: [],
    selected: 0,
    loading: null,

    load(dialog, input) {
      if (this.loading) return this.loading;
      this.loading = fetch("/index.json")
        .then((response) => response.json())
        .then((data) => {
          doco.search.pages = data;
          if (dialog.open) doco.search.render(input.value);
        })
        .catch((error) => {
          this.loading = null;
          console.error("Error:", error);
        });
      return this.loading;
    },

    setup() {
      const dialog = $("#search");
      const input = $("#search-input");

      const show = () => {
        if (dialog.open) return;
        input.value = "";
        doco.search.load(dialog, input);
        doco.search.render("");
        dialog.showModal();
        input.focus();
      };

      $("#search-button").addEventListener("click", show);
      dialog.addEventListener("click", (e) => e.target === dialog && dialog.close());
      input.addEventListener("input", () => doco.search.render(input.value));

      input.addEventListener("keydown", (e) => {
        const links = document.querySelectorAll("#search-results a");
        if (e.key === "ArrowDown" || e.key === "ArrowUp") {
          e.preventDefault();
          const step = e.key === "ArrowDown" ? 1 : -1;
          doco.search.select(Math.max(0, Math.min(links.length - 1, doco.search.selected + step)));
        }

        if (e.key === "Enter" && links[doco.search.selected]) {
          e.preventDefault();
          links[doco.search.selected].click();
          dialog.close();
        }
      });

      // CMD+k or CTRL+k
      addEventListener("keydown", (e) => {
        if (e.key.toLowerCase() === "k" && (e.metaKey || e.ctrlKey)) {
          e.preventDefault();
          show();
        }
      });
    },

    render(value) {
      const query = value.trim().toLowerCase();
      const results = $("#search-results");

      const hits = doco.search.pages
        .map((page) => ({
          page,
          at: query ? page.content.toLowerCase().indexOf(query) : -1,
          inTitle: page.title.toLowerCase().includes(query),
        }))
        .filter((hit) => !query || hit.inTitle || hit.at >= 0);

      // Title matches go first
      if (query) hits.sort((a, b) => b.inTitle - a.inTitle);

      results.replaceChildren(
        ...hits.map(({ page, at }) => {
          const link = element("a", { href: "/" + page.link });
          link.append(element("b", { textContent: page.title }), " ");
          link.append(element("small", { textContent: page.section }));

          if (at >= 0) {
            const end = at + query.length;
            const snippet = element("small");
            snippet.append(
              (at > 40 ? "…" : "") + page.content.slice(Math.max(0, at - 40), at),
              element("mark", { textContent: page.content.slice(at, end) }),
              page.content.slice(end, end + 60) + "…",
            );
            link.append(snippet);
          }

          const item = element("li");
          item.append(link);
          return item;
        }),
      );

      if (hits.length === 0 && query) {
        results.append(element("li", { className: "empty", textContent: "No pages match. Try a shorter word." }));
      }

      doco.search.select(0);
    },

    select(index) {
      doco.search.selected = index;
      document.querySelectorAll("#search-results a").forEach((link, i) => {
        const selected = i === index;
        link.classList.toggle("selected", selected);
        if (selected) {
          link.setAttribute("aria-current", "true");
          link.scrollIntoView({ block: "nearest" });
        } else {
          link.removeAttribute("aria-current");
        }
      });
    },
  },
};

document.addEventListener("DOMContentLoaded", () => {
  doco.replaceYear();
  doco.formatCode();
  doco.setupCopyPage();
  doco.setupTheme();
  doco.setupTOC();
  doco.setupMobileMenu();
  doco.setupImages();
  doco.search.setup();
});
