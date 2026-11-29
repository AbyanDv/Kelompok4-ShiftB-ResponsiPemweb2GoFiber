window.ui = {
  escape(value) {
    if (value === undefined || value === null) return "";
    return String(value)
      .replace(/&/g, "&amp;")
      .replace(/</g, "&lt;")
      .replace(/>/g, "&gt;")
      .replace(/"/g, "&quot;")
      .replace(/'/g, "&#39;");
  },

  formatDate(iso) {
    if (!iso) return "-";
    const date = new Date(iso);
    if (Number.isNaN(date.getTime())) return "-";
    return date.toLocaleDateString("id-ID", {
      day: "numeric",
      month: "long",
      year: "numeric",
    });
  },

  renderNav(activeKey) {
    const nav = document.getElementById("nav");
    if (!nav) return;

    const links = [
      { key: "dashboard", href: "index.html", label: "Dashboard" },
      { key: "divisi", href: "divisi.html", label: "Divisi" },
      { key: "pengurus", href: "pengurus.html", label: "Pengurus" },
      { key: "kegiatan", href: "kegiatan.html", label: "Kegiatan" },
      { key: "profil", href: "profil.html", label: "Profil" },
    ];

    const user = auth.getUser();
    const nama = user ? user.nama : "";
    const role = user ? user.role : "";

    const items = links
      .map((link) => {
        const active = link.key === activeKey;
        return `<a href="${link.href}" class="${active ? "active" : ""}"${active ? ' aria-current="page"' : ""}>${link.label}</a>`;
      })
      .join("");

    nav.className = "nav";
    nav.innerHTML = `
      <div class="nav-bar">
        <a class="brand" href="index.html">SIMORG</a>
        <button type="button" class="nav-toggle" id="navToggle" aria-controls="navDrawer" aria-expanded="false">
          <span class="nav-toggle-bars" aria-hidden="true"><span></span><span></span><span></span></span>
          <span>Menu</span>
        </button>
      </div>
      <dialog class="nav-drawer" id="navDrawer" aria-label="Navigasi SIMORG">
        <div class="nav-drawer-panel">
          <div class="nav-heading">
            <span class="nav-heading-title">Menu</span>
            <button type="button" class="nav-close" id="navClose" aria-label="Tutup menu navigasi">&times;</button>
          </div>
          <nav class="nav-links" aria-label="Navigasi utama">${items}</nav>
          <div class="nav-user">
            <span class="nav-name">${ui.escape(nama)} <span class="badge ${role === "admin" ? "badge-danger" : "badge-info"}">${ui.escape(role)}</span></span>
            <button type="button" class="btn nav-logout" id="navLogout">Logout</button>
          </div>
        </div>
      </dialog>
    `;

    const drawer = document.getElementById("navDrawer");
    const toggle = document.getElementById("navToggle");
    const close = document.getElementById("navClose");
    const panel = drawer.querySelector(".nav-drawer-panel");

    const mobileQuery = typeof window.matchMedia === "function" ? window.matchMedia("(max-width: 900px)") : null;
    const syncDrawerAccess = () => {
      if (!mobileQuery) return;
      drawer.inert = mobileQuery.matches && !drawer.open;
    };
    syncDrawerAccess();
    if (mobileQuery && typeof mobileQuery.addEventListener === "function") {
      mobileQuery.addEventListener("change", syncDrawerAccess);
    }

    const setClosed = () => {
      toggle.setAttribute("aria-expanded", "false");
      syncDrawerAccess();
      toggle.focus();
    };

    const closeDrawer = () => {
      if (!drawer.open) return;
      drawer.close();
      setClosed();
    };

    toggle.addEventListener("click", () => {
      if (drawer.open) return;
      drawer.showModal();
      drawer.inert = false;
      toggle.setAttribute("aria-expanded", "true");
      close.focus();
    });
    close.addEventListener("click", closeDrawer);
    drawer.addEventListener("click", (event) => {
      if (!panel.contains(event.target)) closeDrawer();
    });
    drawer.addEventListener("cancel", (event) => {
      // Escape closes through the same path, so state and focus always reset.
      event.preventDefault();
      closeDrawer();
    });
    drawer.addEventListener("close", setClosed);
    drawer.querySelectorAll(".nav-links a").forEach((link) => {
      link.addEventListener("click", closeDrawer);
    });

    const logout = document.getElementById("navLogout");
    if (logout) {
      logout.addEventListener("click", () => auth.logout());
    }
  },

  toast(message, type = "success") {
    let container = document.querySelector(".toast-container");
    if (!container) {
      container = document.createElement("div");
      container.className = "toast-container";
      container.setAttribute("role", "status");
      container.setAttribute("aria-live", "polite");
      document.body.appendChild(container);
    }

    const el = document.createElement("div");
    el.className = "toast toast-" + (type === "error" ? "error" : "success");
    el.textContent = message;
    container.appendChild(el);

    setTimeout(() => {
      el.remove();
      if (container.children.length === 0) container.remove();
    }, 3000);
  },

  setLoading(containerEl, isLoading) {
    if (!containerEl) return;
    if (isLoading) {
      containerEl.setAttribute("aria-busy", "true");
      containerEl.innerHTML = '<div class="loading" role="status">Memuat...</div>';
      containerEl.dataset.loading = "1";
    } else {
      containerEl.removeAttribute("aria-busy");
      const loading = containerEl.querySelector(".loading");
      if (loading) loading.remove();
      delete containerEl.dataset.loading;
    }
  },

  setButtonLoading(btn, isLoading) {
    if (!btn) return;
    if (isLoading) {
      if (!btn.dataset.originalText) btn.dataset.originalText = btn.textContent;
      btn.disabled = true;
      btn.textContent = "Memuat...";
    } else {
      btn.disabled = false;
      if (btn.dataset.originalText) {
        btn.textContent = btn.dataset.originalText;
        delete btn.dataset.originalText;
      }
    }
  },

  clearFieldErrors(formEl) {
    if (!formEl) return;
    formEl.querySelectorAll(".field-error").forEach((el) => el.remove());
    formEl.querySelectorAll(".invalid").forEach((el) => {
      el.classList.remove("invalid");
      el.removeAttribute("aria-invalid");
      const described = el.getAttribute("aria-describedby");
      if (described && described.startsWith("field-error-")) {
        el.removeAttribute("aria-describedby");
      }
    });
  },

  showFieldErrors(formEl, errors) {
    if (!formEl || !errors) return;
    ui.clearFieldErrors(formEl);

    Object.entries(errors).forEach(([field, message]) => {
      const input = formEl.querySelector(`[name="${field}"]`);
      if (!input) return;

      const errorId = `field-error-${field}`;
      input.classList.add("invalid");
      input.setAttribute("aria-invalid", "true");
      input.setAttribute("aria-describedby", errorId);

      const small = document.createElement("small");
      small.id = errorId;
      small.className = "field-error";
      small.textContent = message;
      input.insertAdjacentElement("afterend", small);
    });
  },

  confirm(message) {
    return new Promise((resolve) => {
      const dialog = document.createElement("dialog");
      dialog.className = "modal";
      dialog.setAttribute("role", "alertdialog");
      dialog.setAttribute("aria-label", "Konfirmasi tindakan");
      dialog.innerHTML = `
        <div class="modal-body">
          <p id="confirmMessage">${ui.escape(message)}</p>
          <div class="modal-actions">
            <button type="button" class="btn" data-confirm="no">Batal</button>
            <button type="button" class="btn btn-danger" data-confirm="yes">Ya</button>
          </div>
        </div>
      `;
      dialog.setAttribute("aria-describedby", "confirmMessage");

      document.body.appendChild(dialog);
      let answered = false;

      dialog.querySelector('[data-confirm="yes"]').addEventListener("click", () => {
        answered = true;
        dialog.close();
        resolve(true);
      });
      dialog.querySelector('[data-confirm="no"]').addEventListener("click", () => {
        dialog.close();
      });
      dialog.addEventListener("close", () => {
        if (!answered) resolve(false);
        dialog.remove();
      });

      dialog.showModal();
    });
  },

  renderPagination(containerEl, meta, onPageChange) {
    if (!containerEl) return;
    if (!meta) {
      containerEl.innerHTML = "";
      return;
    }

    const page = meta.page || 1;
    const totalPages = meta.total_pages || 0;
    const total = meta.total || 0;

    const pages = [];
    const start = Math.max(1, page - 2);
    const end = Math.min(totalPages, page + 2);
    if (start > 1) pages.push(1);
    if (start > 2) pages.push("...");
    for (let i = start; i <= end; i++) pages.push(i);
    if (end < totalPages - 1) pages.push("...");
    if (end < totalPages) pages.push(totalPages);

    const numbers = pages
      .map((p) =>
        p === "..."
          ? '<span class="pagination-gap">...</span>'
          : `<button type="button" class="btn btn-sm ${p === page ? "btn-primary" : ""}" data-page="${p}"${p === page ? ' aria-current="page"' : ""}>${p}</button>`
      )
      .join("");

    containerEl.innerHTML = `
      <nav class="pagination" aria-label="Navigasi halaman">
        <button type="button" class="btn btn-sm" data-page="${page - 1}" ${page <= 1 ? "disabled" : ""}>Prev</button>
        ${numbers}
        <button type="button" class="btn btn-sm" data-page="${page + 1}" ${page >= totalPages ? "disabled" : ""}>Next</button>
        <span class="pagination-info">Halaman ${page} dari ${totalPages || 1} (total ${total})</span>
      </nav>
    `;

    containerEl.querySelectorAll("button[data-page]").forEach((btn) => {
      btn.addEventListener("click", () => {
        const target = Number(btn.dataset.page);
        if (target >= 1 && target <= totalPages && target !== page) {
          onPageChange(target);
        }
      });
    });
  },
};

// Show the scroll hint only while its table actually overflows.
if (typeof document.querySelectorAll === "function") {
  const watchTableHints = () => {
    if (typeof MutationObserver !== "function" || typeof ResizeObserver !== "function") return;

    document.querySelectorAll(".table-hint").forEach((hint) => {
      const container = hint.nextElementSibling;
      if (!container || container.id !== "tableContainer") return;

      const update = () => {
        hint.hidden = container.scrollWidth <= container.clientWidth;
      };

      new MutationObserver(update).observe(container, { childList: true });
      new ResizeObserver(update).observe(container);
      update();
    });
  };

  if (document.readyState === "loading") {
    document.addEventListener("DOMContentLoaded", watchTableHints);
  } else {
    watchTableHints();
  }
}
