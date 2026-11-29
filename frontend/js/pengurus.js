auth.requireLogin();
ui.renderNav("pengurus");

const tableContainer = document.getElementById("tableContainer");
const paginationEl = document.getElementById("pagination");
const searchInput = document.getElementById("search");
const filterDivisi = document.getElementById("filterDivisi");
const btnTambah = document.getElementById("btnTambah");
const dialog = document.getElementById("formDialog");
const pengurusForm = document.getElementById("pengurusForm");
const dialogTitle = document.getElementById("dialogTitle");
const btnBatal = document.getElementById("btnBatal");
const btnSimpan = document.getElementById("btnSimpan");

const state = {
  page: 1,
  limit: 10,
  search: "",
  divisiId: "",
  editingId: null,
};

let daftarDivisi = [];

if (auth.isAdmin()) {
  btnTambah.hidden = false;
}

function optionDivisi(divisi) {
  return `<option value="${ui.escape(divisi.id)}">${ui.escape(divisi.nama)}</option>`;
}

async function muatDivisi() {
  try {
    const res = await api.get("/divisi", { limit: 100 });
    daftarDivisi = res.data || [];

    const filterValue = filterDivisi.value;
    filterDivisi.innerHTML =
      '<option value="">Semua divisi</option>' + daftarDivisi.map(optionDivisi).join("");
    filterDivisi.value = daftarDivisi.some((d) => String(d.id) === filterValue) ? filterValue : "";

    pengurusForm.divisi_id.innerHTML =
      '<option value="">Pilih divisi</option>' + daftarDivisi.map(optionDivisi).join("");
  } catch (err) {
    ui.toast(err.message, "error");
  }
}

function renderTable(items, meta) {
  if (!items.length) {
    tableContainer.innerHTML = '<p class="table-empty">Belum ada data pengurus.</p>';
    return;
  }

  const offset = (meta.page - 1) * meta.limit;
  const aksi = (item) =>
    auth.isAdmin()
      ? `<button type="button" class="btn btn-sm" data-action="edit" data-id="${ui.escape(item.id)}">Edit</button>
         <button type="button" class="btn btn-sm btn-danger" data-action="delete" data-id="${ui.escape(item.id)}">Hapus</button>`
      : "-";

  tableContainer.innerHTML = `
    <table class="table">
      <thead>
        <tr>
          <th>No</th>
          <th>Nama</th>
          <th>NIM</th>
          <th>Jabatan</th>
          <th>Divisi</th>
          <th>No HP</th>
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
            <td class="cell-nowrap">${ui.escape(item.nim)}</td>
            <td>${ui.escape(item.jabatan)}</td>
            <td>${item.divisi ? ui.escape(item.divisi.nama) : "-"}</td>
            <td class="cell-nowrap">${ui.escape(item.no_hp) || "-"}</td>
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
    const res = await api.get("/pengurus", {
      page: state.page,
      limit: state.limit,
      search: state.search,
      divisi_id: state.divisiId,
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
  dialogTitle.textContent = item ? "Edit Pengurus" : "Tambah Pengurus";
  pengurusForm.reset();
  ui.clearFieldErrors(pengurusForm);

  if (item) {
    pengurusForm.nama.value = item.nama || "";
    pengurusForm.nim.value = item.nim || "";
    pengurusForm.jabatan.value = item.jabatan || "";
    pengurusForm.no_hp.value = item.no_hp || "";
    pengurusForm.divisi_id.value = item.divisi_id ? String(item.divisi_id) : "";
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
      const res = await api.get("/pengurus/" + id);
      bukaDialog(res.data);
    } catch (err) {
      ui.toast(err.message, "error");
    }
    return;
  }

  if (btn.dataset.action === "delete") {
    const setuju = await ui.confirm("Hapus pengurus ini?");
    if (!setuju) return;

    try {
      await api.delete("/pengurus/" + id);
      ui.toast("Pengurus berhasil dihapus", "success");
      muatData();
    } catch (err) {
      ui.toast(err.message, "error");
    }
  }
});

pengurusForm.addEventListener("submit", async (event) => {
  event.preventDefault();
  ui.clearFieldErrors(pengurusForm);
  ui.setButtonLoading(btnSimpan, true);

  const payload = {
    nama: pengurusForm.nama.value.trim(),
    nim: pengurusForm.nim.value.trim(),
    jabatan: pengurusForm.jabatan.value.trim(),
    no_hp: pengurusForm.no_hp.value.trim(),
    divisi_id: Number(pengurusForm.divisi_id.value),
  };

  try {
    if (state.editingId) {
      await api.put("/pengurus/" + state.editingId, payload);
      ui.toast("Pengurus berhasil diperbarui", "success");
    } else {
      await api.post("/pengurus", payload);
      ui.toast("Pengurus berhasil dibuat", "success");
    }
    dialog.close();
    muatData();
  } catch (err) {
    ui.toast(err.message, "error");
    if (err.errors) ui.showFieldErrors(pengurusForm, err.errors);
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

filterDivisi.addEventListener("change", () => {
  state.divisiId = filterDivisi.value;
  state.page = 1;
  muatData();
});

(async function init() {
  await muatDivisi();
  muatData();
})();
