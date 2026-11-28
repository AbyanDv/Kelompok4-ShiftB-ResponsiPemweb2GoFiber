auth.requireLogin();
ui.renderNav("divisi");

const tableContainer = document.getElementById("tableContainer");
const paginationEl = document.getElementById("pagination");
const searchInput = document.getElementById("search");
const btnTambah = document.getElementById("btnTambah");
const dialog = document.getElementById("formDialog");
const divisiForm = document.getElementById("divisiForm");
const dialogTitle = document.getElementById("dialogTitle");
const btnBatal = document.getElementById("btnBatal");
const btnSimpan = document.getElementById("btnSimpan");

const state = {
  page: 1,
  limit: 10,
  search: "",
  editingId: null,
};

if (auth.isAdmin()) {
  btnTambah.hidden = false;
}

function renderTable(items, meta) {
  if (!items.length) {
    tableContainer.innerHTML = '<p class="table-empty">Belum ada data divisi.</p>';
    return;
  }

  const offset = (meta.page - 1) * meta.limit;
  const aksi = (item) =>
    auth.isAdmin()
      ? `<button type="button" class="btn btn-sm" data-action="edit" data-id="${item.id}">Edit</button>
         <button type="button" class="btn btn-sm btn-danger" data-action="delete" data-id="${item.id}">Hapus</button>`
      : "-";

  tableContainer.innerHTML = `
    <table class="table">
      <thead>
        <tr>
          <th>No</th>
          <th>Nama</th>
          <th>Deskripsi</th>
          <th>Aksi</th>
        </tr>
      </thead>
      <tbody>
        ${items
          .map(
            (item, index) => `
          <tr>
            <td>${offset + index + 1}</td>
            <td>${ui.escape(item.nama)}</td>
            <td>${ui.escape(item.deskripsi) || "-"}</td>
            <td>${aksi(item)}</td>
          </tr>`
          )
          .join("")}
      </tbody>
    </table>
  `;
}

async function muatData() {
  ui.setLoading(tableContainer, true);
  try {
    const res = await api.get("/divisi", {
      page: state.page,
      limit: state.limit,
      search: state.search,
    });

    const meta = res.meta;
    if (meta.total_pages > 0 && state.page > meta.total_pages) {
      state.page = meta.total_pages;
      return muatData();
    }

    renderTable(res.data, meta);
    ui.renderPagination(paginationEl, meta, (page) => {
      state.page = page;
      muatData();
    });
  } catch (err) {
    tableContainer.innerHTML = '<p class="table-empty">Data gagal dimuat.</p>';
    ui.toast(err.message, "error");
  } finally {
    ui.setLoading(tableContainer, false);
  }
}

function bukaDialog(item) {
  state.editingId = item ? item.id : null;
  dialogTitle.textContent = item ? "Edit Divisi" : "Tambah Divisi";
  divisiForm.reset();
  ui.clearFieldErrors(divisiForm);

  if (item) {
    divisiForm.nama.value = item.nama;
    divisiForm.deskripsi.value = item.deskripsi || "";
  }

  dialog.showModal();
}

btnTambah.addEventListener("click", () => bukaDialog(null));
btnBatal.addEventListener("click", () => dialog.close());

tableContainer.addEventListener("click", async (event) => {
  const btn = event.target.closest("button[data-action]");
  if (!btn) return;

  const id = btn.dataset.id;

  if (btn.dataset.action === "edit") {
    try {
      const res = await api.get("/divisi/" + id);
      bukaDialog(res.data);
    } catch (err) {
      ui.toast(err.message, "error");
    }
    return;
  }

  if (btn.dataset.action === "delete") {
    const setuju = await ui.confirm("Hapus divisi ini?");
    if (!setuju) return;

    try {
      await api.delete("/divisi/" + id);
      ui.toast("Divisi berhasil dihapus", "success");
      muatData();
    } catch (err) {
      ui.toast(err.message, "error");
    }
  }
});

divisiForm.addEventListener("submit", async (event) => {
  event.preventDefault();
  ui.clearFieldErrors(divisiForm);
  ui.setButtonLoading(btnSimpan, true);

  const payload = {
    nama: divisiForm.nama.value.trim(),
    deskripsi: divisiForm.deskripsi.value.trim(),
  };

  try {
    if (state.editingId) {
      await api.put("/divisi/" + state.editingId, payload);
      ui.toast("Divisi berhasil diperbarui", "success");
    } else {
      await api.post("/divisi", payload);
      ui.toast("Divisi berhasil dibuat", "success");
    }
    dialog.close();
    muatData();
  } catch (err) {
    ui.toast(err.message, "error");
    if (err.errors) ui.showFieldErrors(divisiForm, err.errors);
  } finally {
    ui.setButtonLoading(btnSimpan, false);
  }
});

let debounce;
searchInput.addEventListener("input", () => {
  clearTimeout(debounce);
  debounce = setTimeout(() => {
    state.search = searchInput.value.trim();
    state.page = 1;
    muatData();
  }, 400);
});

muatData();
