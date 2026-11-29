auth.requireLogin();
ui.renderNav("kegiatan");

const tableContainer = document.getElementById("tableContainer");
const paginationEl = document.getElementById("pagination");
const searchInput = document.getElementById("search");
const filterStatus = document.getElementById("filterStatus");
const filterDivisi = document.getElementById("filterDivisi");
const btnTambah = document.getElementById("btnTambah");
const dialog = document.getElementById("formDialog");
const kegiatanForm = document.getElementById("kegiatanForm");
const dialogTitle = document.getElementById("dialogTitle");
const btnBatal = document.getElementById("btnBatal");
const btnSimpan = document.getElementById("btnSimpan");

const state = {
  page: 1,
  limit: 10,
  search: "",
  status: "",
  divisiId: "",
  editingId: null,
};

const STATUS_META = {
  rencana: { label: "Rencana", badge: "badge-info" },
  berjalan: { label: "Berjalan", badge: "badge-warning" },
  selesai: { label: "Selesai", badge: "badge-success" },
  batal: { label: "Batal", badge: "badge-danger" },
};

let daftarDivisi = [];

function opsiDivisi(divisi) {
  return `<option value="${ui.escape(divisi.id)}">${ui.escape(divisi.nama)}</option>`;
}

function badgeStatus(status) {
  const meta = STATUS_META[status] || { label: status, badge: "badge-info" };
  return `<span class="badge ${meta.badge}">${ui.escape(meta.label)}</span>`;
}

async function muatDivisi() {
  try {
    const res = await api.get("/divisi", { limit: 100 });
    daftarDivisi = res.data || [];

    const filterValue = filterDivisi.value;
    filterDivisi.innerHTML =
      '<option value="">Semua divisi</option>' + daftarDivisi.map(opsiDivisi).join("");
    filterDivisi.value = daftarDivisi.some((d) => String(d.id) === filterValue)
      ? filterValue
      : "";

    kegiatanForm.divisi_id.innerHTML =
      '<option value="">Pilih divisi</option>' + daftarDivisi.map(opsiDivisi).join("");
  } catch (err) {
    ui.toast(err.message, "error");
  }
}

function renderTable(items, meta) {
  if (!items.length) {
    tableContainer.innerHTML = '<p class="table-empty">Belum ada data kegiatan.</p>';
    return;
  }

  const offset = (meta.page - 1) * meta.limit;
  const aksi = (item) => {
    const edit = `<button type="button" class="btn btn-sm" data-action="edit" data-id="${ui.escape(item.id)}">Edit</button>`;
    if (!auth.isAdmin()) return edit;
    const hapus = `<button type="button" class="btn btn-sm btn-danger" data-action="delete" data-id="${ui.escape(item.id)}">Hapus</button>`;
    return edit + " " + hapus;
  };

  tableContainer.innerHTML = `
    <table class="table">
      <thead>
        <tr>
          <th>No</th>
          <th>Judul</th>
          <th>Tanggal</th>
          <th>Lokasi</th>
          <th>Divisi</th>
          <th>Status</th>
          <th>Aksi</th>
        </tr>
      </thead>
      <tbody>
        ${items
          .map(
            (item, index) => `
          <tr>
            <td>${offset + index + 1}</td>
            <td>${ui.escape(item.judul)}</td>
            <td class="cell-nowrap">${ui.formatDate(item.tanggal)}</td>
            <td>${ui.escape(item.lokasi)}</td>
            <td>${item.divisi ? ui.escape(item.divisi.nama) : "-"}</td>
            <td>${badgeStatus(item.status)}</td>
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
    const res = await api.get("/kegiatan", {
      page: state.page,
      limit: state.limit,
      search: state.search,
      status: state.status,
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
  dialogTitle.textContent = item ? "Edit Kegiatan" : "Tambah Kegiatan";
  kegiatanForm.reset();
  ui.clearFieldErrors(kegiatanForm);

  if (item) {
    kegiatanForm.judul.value = item.judul || "";
    kegiatanForm.deskripsi.value = item.deskripsi || "";
    kegiatanForm.lokasi.value = item.lokasi || "";
    kegiatanForm.tanggal.value = item.tanggal ? item.tanggal.slice(0, 10) : "";
    kegiatanForm.status.value = item.status || "rencana";
    kegiatanForm.divisi_id.value = item.divisi_id ? String(item.divisi_id) : "";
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
      const res = await api.get("/kegiatan/" + id);
      bukaDialog(res.data);
    } catch (err) {
      ui.toast(err.message, "error");
    }
    return;
  }

  if (btn.dataset.action === "delete") {
    const setuju = await ui.confirm("Hapus kegiatan ini?");
    if (!setuju) return;

    try {
      await api.delete("/kegiatan/" + id);
      ui.toast("Kegiatan berhasil dihapus", "success");
      muatData();
    } catch (err) {
      ui.toast(err.message, "error");
    }
  }
});

kegiatanForm.addEventListener("submit", async (event) => {
  event.preventDefault();
  ui.clearFieldErrors(kegiatanForm);
  ui.setButtonLoading(btnSimpan, true);

  const payload = {
    judul: kegiatanForm.judul.value.trim(),
    deskripsi: kegiatanForm.deskripsi.value.trim(),
    lokasi: kegiatanForm.lokasi.value.trim(),
    tanggal: kegiatanForm.tanggal.value,
    status: kegiatanForm.status.value,
    divisi_id: Number(kegiatanForm.divisi_id.value),
  };

  try {
    if (state.editingId) {
      await api.put("/kegiatan/" + state.editingId, payload);
      ui.toast("Kegiatan berhasil diperbarui", "success");
    } else {
      await api.post("/kegiatan", payload);
      ui.toast("Kegiatan berhasil dibuat", "success");
    }
    dialog.close();
    muatData();
  } catch (err) {
    ui.toast(err.message, "error");
    if (err.errors) ui.showFieldErrors(kegiatanForm, err.errors);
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

filterStatus.addEventListener("change", () => {
  state.status = filterStatus.value;
  state.page = 1;
  muatData();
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
