(function () {
  if (!Auth.requireLogin()) return;

  var $ = function (id) { return document.getElementById(id); };
  var admin = Auth.isAdmin();
  var KONDISI_LABEL = { baik: 'Baik', rusak_ringan: 'Rusak ringan', rusak_berat: 'Rusak berat' };
  var state = { page: 1, search: '', labId: '', kondisi: '', editId: null, nomorMuat: 0 };
  var labs = []; // dipakai untuk dropdown filter sekaligus pilihan pada form

  var dialogForm = $('dlg-alat');
  var dialogDetail = $('dlg-detail');
  var form = $('form-alat');
  var formAlert = $('alat-alert');

  function tombol(label, kelas, aksi) {
    return UI.el('button', { type: 'button', class: 'btn ' + kelas, onclick: aksi }, label);
  }

  function tampilStatus() {
    $('alat-status').replaceChildren.apply($('alat-status'), arguments);
  }

  function namaLab(alat) {
    if (alat.lab && alat.lab.nama) return alat.lab.nama;
    var cocok = labs.filter(function (lab) { return lab.id === alat.lab_id; })[0];
    return cocok ? cocok.nama : 'Lab #' + alat.lab_id;
  }

  // Dropdown lab dipakai oleh filter dan form; gagal memuat tidak menghalangi
  // halaman untuk menampilkan data alat.
  async function muatLab() {
    try {
      var res = await Api.get('/api/lab', { page: 1, limit: 100 });
      labs = res.data || [];
    } catch (err) {
      labs = [];
      UI.toast('Daftar lab tidak dapat dimuat: ' + err.message, 'error');
    }

    var pilihanFilter = labs.map(function (lab) {
      return UI.el('option', { value: String(lab.id) }, lab.nama);
    });
    $('alat-lab-filter').replaceChildren(
      UI.el('option', { value: '' }, 'Semua lab'),
      pilihanFilter
    );

    var pilihanForm = labs.map(function (lab) {
      return UI.el('option', { value: String(lab.id) }, lab.nama);
    });
    $('alat-lab').replaceChildren(UI.el('option', { value: '' }, 'Pilih lab'), pilihanForm);
  }

  async function muat() {
    // Hanya respons permintaan terbaru yang ditampilkan.
    var nomor = ++state.nomorMuat;
    tampilStatus(UI.el('p', { class: 'state-loading' }, 'Memuat data alat...'));
    $('alat-wadah').hidden = true;
    $('alat-halaman').replaceChildren();

    try {
      var res = await Api.get('/api/alat', {
        page: state.page,
        limit: 10,
        search: state.search,
        lab_id: state.labId,
        kondisi: state.kondisi
      });
      if (nomor !== state.nomorMuat) return;

      // Misalnya setelah menghapus satu-satunya data di halaman terakhir.
      if (state.page > 1 && state.page > res.meta.total_halaman) {
        state.page = Math.max(res.meta.total_halaman, 1);
        return muat();
      }

      var daftar = res.data || [];
      $('alat-baris').replaceChildren.apply($('alat-baris'), daftar.map(baris));
      $('alat-wadah').hidden = daftar.length === 0;
      if (daftar.length) tampilStatus();
      else tampilStatus(UI.el('p', { class: 'state' }, 'Tidak ada alat yang ditemukan.'));

      UI.renderPagination($('alat-halaman'), res.meta, function (page) {
        state.page = page;
        muat();
      });
    } catch (err) {
      if (nomor !== state.nomorMuat) return;
      tampilStatus(
        UI.el('div', { class: 'state' },
          UI.el('p', { class: 'state-title' }, 'Data alat tidak dapat dimuat'),
          UI.el('p', null, err.message),
          tombol('Coba lagi', 'btn-secondary', muat))
      );
    }
  }

  function baris(alat) {
    var aksi = UI.el('div', { class: 'alat-aksi' },
      tombol('Detail', 'btn-secondary', function () { bukaDetail(alat.id); }),
      admin ? tombol('Edit', 'btn-secondary', function () { bukaForm(alat); }) : null,
      admin ? tombol('Hapus', 'btn-danger', function () { hapus(alat); }) : null);

    return UI.el('tr', null,
      UI.el('td', null, alat.nama),
      UI.el('td', { class: 'num nowrap' }, alat.kode),
      UI.el('td', null, namaLab(alat)),
      UI.el('td', { class: 'num' }, String(alat.jumlah)),
      UI.el('td', null, UI.el('span', { class: 'chip' }, KONDISI_LABEL[alat.kondisi] || alat.kondisi)),
      UI.el('td', null, aksi));
  }

  async function bukaDetail(id) {
    try {
      var alat = (await Api.get('/api/alat/' + id)).data;
      $('alat-detail-nama').textContent = alat.nama;
      $('alat-detail-info').textContent = 'Kode ' + alat.kode + ' di ' + namaLab(alat) + ', ' + alat.jumlah + ' unit.';
      $('alat-detail-kondisi').textContent = 'Kondisi: ' + (KONDISI_LABEL[alat.kondisi] || alat.kondisi);
      $('alat-detail-waktu').textContent = 'Diperbarui ' + UI.formatTanggal(alat.updated_at) + '.';
      dialogDetail.showModal();
    } catch (err) {
      UI.toast(err.message, 'error');
    }
  }

  function bukaForm(alat) {
    form.reset();
    UI.clearFormErrors(form);
    UI.hideAlert(formAlert);
    state.editId = alat ? alat.id : null;
    $('dlg-alat-judul').textContent = alat ? 'Edit alat' : 'Tambah alat';
    if (alat) {
      form.elements.lab_id.value = alat.lab_id ? String(alat.lab_id) : '';
      form.elements.nama.value = alat.nama || '';
      form.elements.kode.value = alat.kode || '';
      form.elements.jumlah.value = alat.jumlah;
      form.elements.kondisi.value = alat.kondisi || '';
    }
    dialogForm.showModal();
    form.elements.lab_id.focus();
  }

  async function simpan(event) {
    event.preventDefault();
    UI.clearFormErrors(form);
    UI.hideAlert(formAlert);

    var body = {
      lab_id: Math.trunc(Number(form.elements.lab_id.value)),
      nama: form.elements.nama.value,
      kode: form.elements.kode.value,
      jumlah: Math.trunc(Number(form.elements.jumlah.value)),
      kondisi: form.elements.kondisi.value
    };

    var button = $('alat-simpan');
    UI.setLoading(button, true, 'Menyimpan...');
    try {
      if (state.editId) await Api.put('/api/alat/' + state.editId, body);
      else await Api.post('/api/alat', body);
      dialogForm.close();
      UI.toast(state.editId ? 'Alat diubah.' : 'Alat ditambahkan.', 'ok');
      muat();
    } catch (err) {
      if (err.status === 422 && err.errors) {
        var sisa = UI.showFormErrors(form, err.errors);
        if (sisa.length) UI.showAlert(formAlert, sisa.join(' '));
      } else {
        UI.showAlert(formAlert, err.message);
      }
    } finally {
      UI.setLoading(button, false);
    }
  }

  async function hapus(alat) {
    var yakin = await UI.confirm({
      judul: 'Hapus alat?',
      pesan: 'Alat "' + alat.nama + '" (' + alat.kode + ') akan dihapus.',
      aksi: 'Hapus',
      bahaya: true
    });
    if (!yakin) return;
    try {
      await Api.del('/api/alat/' + alat.id);
      UI.toast('Alat dihapus.', 'ok');
      muat();
    } catch (err) {
      UI.toast(err.message, 'error');
    }
  }

  $('alat-tambah').hidden = !admin;
  $('alat-tambah').addEventListener('click', function () { bukaForm(null); });
  form.addEventListener('submit', simpan);
  document.querySelectorAll('[data-tutup]').forEach(function (button) {
    button.addEventListener('click', function () { button.closest('dialog').close(); });
  });
  $('alat-cari').addEventListener('submit', function (event) {
    event.preventDefault();
    state.search = $('alat-kata').value.trim();
    state.labId = $('alat-lab-filter').value;
    state.kondisi = $('alat-kondisi-filter').value;
    state.page = 1;
    muat();
  });

  muatLab().then(muat);
})();
