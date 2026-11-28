(function () {
  if (!Auth.requireLogin()) return;

  var $ = function (id) { return document.getElementById(id); };
  var admin = Auth.isAdmin();
  var state = { page: 1, search: '', editId: null, nomorMuat: 0 };

  var dialogForm = $('dlg-lab');
  var dialogDetail = $('dlg-detail');
  var form = $('form-lab');
  var formAlert = $('lab-alert');

  function tombol(label, kelas, aksi) {
    return UI.el('button', { type: 'button', class: 'btn ' + kelas, onclick: aksi }, label);
  }

  function tampilStatus() {
    $('lab-status').replaceChildren.apply($('lab-status'), arguments);
  }

  async function muat() {
    // Hanya respons permintaan terbaru yang ditampilkan.
    var nomor = ++state.nomorMuat;
    tampilStatus(UI.el('p', { class: 'state-loading' }, 'Memuat data lab...'));
    $('lab-wadah').hidden = true;
    $('lab-halaman').replaceChildren();

    try {
      var res = await Api.get('/api/lab', { page: state.page, limit: 10, search: state.search });
      if (nomor !== state.nomorMuat) return;

      // Misalnya setelah menghapus satu-satunya data di halaman terakhir.
      if (state.page > 1 && state.page > res.meta.total_halaman) {
        state.page = Math.max(res.meta.total_halaman, 1);
        return muat();
      }

      var daftar = res.data || [];
      $('lab-baris').replaceChildren.apply($('lab-baris'), daftar.map(baris));
      $('lab-wadah').hidden = daftar.length === 0;
      if (daftar.length) tampilStatus();
      else tampilStatus(UI.el('p', { class: 'state' }, 'Tidak ada lab yang ditemukan.'));

      UI.renderPagination($('lab-halaman'), res.meta, function (page) {
        state.page = page;
        muat();
      });
    } catch (err) {
      if (nomor !== state.nomorMuat) return;
      tampilStatus(
        UI.el('div', { class: 'state' },
          UI.el('p', { class: 'state-title' }, 'Data lab tidak dapat dimuat'),
          UI.el('p', null, err.message),
          tombol('Coba lagi', 'btn-secondary', muat))
      );
    }
  }

  function baris(lab) {
    var aksi = UI.el('div', { class: 'lab-aksi' },
      tombol('Detail', 'btn-secondary', function () { bukaDetail(lab.id); }),
      admin ? tombol('Edit', 'btn-secondary', function () { bukaForm(lab); }) : null,
      admin ? tombol('Hapus', 'btn-danger', function () { hapus(lab); }) : null);

    return UI.el('tr', null,
      UI.el('td', null, lab.nama),
      UI.el('td', null, lab.lokasi),
      UI.el('td', { class: 'num' }, String(lab.kapasitas)),
      UI.el('td', null, aksi));
  }

  async function bukaDetail(id) {
    try {
      var lab = (await Api.get('/api/lab/' + id)).data;
      $('lab-detail-nama').textContent = lab.nama;
      $('lab-detail-info').textContent = lab.lokasi + ', kapasitas ' + lab.kapasitas + ' orang';
      $('lab-detail-deskripsi').textContent = lab.deskripsi || 'Tidak ada deskripsi.';
      var alat = lab.alat || [];
      var item = alat.length
        ? alat.map(function (a) {
            return UI.el('li', null, a.nama + ' (' + a.kode + '): ' + a.jumlah + ' unit, ' + String(a.kondisi).replace('_', ' '));
          })
        : [UI.el('li', null, 'Belum ada alat.')];
      $('lab-detail-alat').replaceChildren.apply($('lab-detail-alat'), item);
      dialogDetail.showModal();
    } catch (err) {
      UI.toast(err.message, 'error');
    }
  }

  function bukaForm(lab) {
    form.reset();
    UI.clearFormErrors(form);
    UI.hideAlert(formAlert);
    state.editId = lab ? lab.id : null;
    $('dlg-lab-judul').textContent = lab ? 'Edit lab' : 'Tambah lab';
    if (lab) {
      ['nama', 'lokasi', 'kapasitas', 'deskripsi'].forEach(function (field) {
        form.elements[field].value = lab[field] || '';
      });
    }
    dialogForm.showModal();
    form.elements.nama.focus();
  }

  async function simpan(event) {
    event.preventDefault();
    UI.clearFormErrors(form);
    UI.hideAlert(formAlert);

    var body = {
      nama: form.elements.nama.value,
      lokasi: form.elements.lokasi.value,
      kapasitas: Math.trunc(Number(form.elements.kapasitas.value)),
      deskripsi: form.elements.deskripsi.value
    };

    var button = $('lab-simpan');
    UI.setLoading(button, true, 'Menyimpan...');
    try {
      if (state.editId) await Api.put('/api/lab/' + state.editId, body);
      else await Api.post('/api/lab', body);
      dialogForm.close();
      UI.toast(state.editId ? 'Lab diubah.' : 'Lab ditambahkan.', 'ok');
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

  async function hapus(lab) {
    var yakin = await UI.confirm({
      judul: 'Hapus lab?',
      pesan: 'Lab "' + lab.nama + '" akan dihapus.',
      aksi: 'Hapus',
      bahaya: true
    });
    if (!yakin) return;
    try {
      await Api.del('/api/lab/' + lab.id);
      UI.toast('Lab dihapus.', 'ok');
      muat();
    } catch (err) {
      UI.toast(err.message, 'error');
    }
  }

  $('lab-tambah').hidden = !admin;
  $('lab-tambah').addEventListener('click', function () { bukaForm(null); });
  form.addEventListener('submit', simpan);
  document.querySelectorAll('[data-tutup]').forEach(function (button) {
    button.addEventListener('click', function () { button.closest('dialog').close(); });
  });
  $('lab-cari').addEventListener('submit', function (event) {
    event.preventDefault();
    state.search = $('lab-kata').value.trim();
    state.page = 1;
    muat();
  });

  muat();
})();