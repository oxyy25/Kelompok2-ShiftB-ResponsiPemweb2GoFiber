(function () {
  if (!Auth.requireLogin()) return;

  var $ = function (id) { return document.getElementById(id); };
  var admin = Auth.isAdmin();
  var me = Auth.getUser() || {};
  var state = { page: 1, status: '', labId: '', tanggal: '', editId: null, statusId: null, statusBaru: '', nomorMuat: 0 };
  var labs = []; // dipakai oleh dropdown filter dan form

  // Dari tautan dashboard: peminjaman.html?status=menunggu
  var awal = new URLSearchParams(window.location.search).get('status');
  if (awal && UI.STATUS_LABEL[awal]) state.status = awal;

  var dialogForm = $('dlg-pem');
  var dialogStatus = $('dlg-status');
  var dialogDetail = $('dlg-detail');
  var form = $('form-pem');
  var formAlert = $('pem-alert');
  var formStatus = $('form-status');
  var statusAlert = $('status-alert');

  var JUDUL_STATUS = { disetujui: 'Setujui peminjaman', ditolak: 'Tolak peminjaman', selesai: 'Tandai selesai' };

  function tombol(label, kelas, aksi) {
    return UI.el('button', { type: 'button', class: 'btn ' + kelas, onclick: aksi }, label);
  }

  function tampilStatus() {
    $('pem-status').replaceChildren.apply($('pem-status'), arguments);
  }

  function namaLab(item) {
    if (item.lab && item.lab.nama) return item.lab.nama;
    var cocok = labs.filter(function (lab) { return lab.id === item.lab_id; })[0];
    return cocok ? cocok.nama : 'Lab #' + item.lab_id;
  }

  function hariIni() {
    var d = new Date();
    var bulan = String(d.getMonth() + 1).padStart(2, '0');
    var hari = String(d.getDate()).padStart(2, '0');
    return d.getFullYear() + '-' + bulan + '-' + hari;
  }

  async function muatLab() {
    try {
      var res = await Api.get('/api/lab', { page: 1, limit: 100 });
      labs = res.data || [];
    } catch (err) {
      labs = [];
      UI.toast('Daftar lab tidak dapat dimuat: ' + err.message, 'error');
    }
    // replaceChildren tidak membuka array, jadi daftar option harus digabung
    // ke satu array lalu dipanggil lewat apply.
    function isiPilihan(select, labelAwal) {
      var opsi = [UI.el('option', { value: '' }, labelAwal)].concat(
        labs.map(function (lab) { return UI.el('option', { value: String(lab.id) }, lab.nama); })
      );
      select.replaceChildren.apply(select, opsi);
    }
    isiPilihan($('pem-lab-filter'), 'Semua lab');
    isiPilihan($('pem-lab'), 'Pilih lab');
  }

  async function muat() {
    // Hanya respons permintaan terbaru yang ditampilkan.
    var nomor = ++state.nomorMuat;
    tampilStatus(UI.el('p', { class: 'state-loading' }, 'Memuat data peminjaman...'));
    $('pem-wadah').hidden = true;
    $('pem-halaman').replaceChildren();

    try {
      var res = await Api.get('/api/peminjaman', {
        page: state.page,
        limit: 10,
        status: state.status,
        lab_id: state.labId,
        tanggal: state.tanggal
      });
      if (nomor !== state.nomorMuat) return;

      // Misalnya setelah menghapus satu-satunya data di halaman terakhir.
      if (state.page > 1 && state.page > res.meta.total_halaman) {
        state.page = Math.max(res.meta.total_halaman, 1);
        return muat();
      }

      var daftar = res.data || [];
      $('pem-baris').replaceChildren.apply($('pem-baris'), daftar.map(baris));
      $('pem-wadah').hidden = daftar.length === 0;
      if (daftar.length) tampilStatus();
      else tampilStatus(UI.el('p', { class: 'state' }, 'Tidak ada peminjaman yang ditemukan.'));

      UI.renderPagination($('pem-halaman'), res.meta, function (page) {
        state.page = page;
        muat();
      });
    } catch (err) {
      if (nomor !== state.nomorMuat) return;
      tampilStatus(
        UI.el('div', { class: 'state' },
          UI.el('p', { class: 'state-title' }, 'Data peminjaman tidak dapat dimuat'),
          UI.el('p', null, err.message),
          tombol('Coba lagi', 'btn-secondary', muat))
      );
    }
  }

  function baris(item) {
    var milik = item.user_id === me.id;
    var menunggu = item.status === 'menunggu';

    var aksi = UI.el('div', { class: 'peminjaman-aksi' },
      tombol('Detail', 'btn-secondary', function () { bukaDetail(item.id); }),
      milik && menunggu ? tombol('Edit', 'btn-secondary', function () { bukaForm(item); }) : null,
      admin && menunggu ? tombol('Setujui', 'btn-primary', function () { bukaStatus(item, 'disetujui'); }) : null,
      admin && menunggu ? tombol('Tolak', 'btn-danger', function () { bukaStatus(item, 'ditolak'); }) : null,
      admin && item.status === 'disetujui' ? tombol('Selesai', 'btn-secondary', function () { bukaStatus(item, 'selesai'); }) : null,
      admin ? tombol('Hapus', 'btn-danger', function () { hapus(item, false); }) : null,
      !admin && milik && menunggu ? tombol('Batalkan', 'btn-danger', function () { hapus(item, true); }) : null);

    var pemohon = item.user || {};
    return UI.el('tr', null,
      UI.el('td', null, namaLab(item)),
      admin ? UI.el('td', null, pemohon.nama || 'Pengguna #' + item.user_id) : null,
      UI.el('td', { class: 'nowrap' }, UI.formatTanggal(item.tanggal)),
      UI.el('td', { class: 'num nowrap' }, UI.formatJam(item.jam_mulai, item.jam_selesai)),
      UI.el('td', null, item.keperluan),
      UI.el('td', null,
        UI.statusChip(item.status),
        item.catatan ? UI.el('p', { class: 'row-note' }, 'Catatan: ' + item.catatan) : null),
      UI.el('td', null, aksi));
  }

  function kv(label, value) {
    return UI.el('div', { class: 'kv-row' }, UI.el('dt', null, label), UI.el('dd', null, value));
  }

  async function bukaDetail(id) {
    try {
      var item = (await Api.get('/api/peminjaman/' + id)).data;
      var isi = [
        kv('Lab', namaLab(item)),
        kv('Tanggal', UI.formatTanggal(item.tanggal)),
        kv('Jam', UI.formatJam(item.jam_mulai, item.jam_selesai)),
        kv('Keperluan', item.keperluan),
        kv('Status', UI.statusChip(item.status))
      ];
      if (admin && item.user) isi.push(kv('Pemohon', item.user.nama + ' (' + item.user.email + ')'));
      if (item.catatan) isi.push(kv('Catatan admin', item.catatan));
      isi.push(kv('Diajukan', UI.formatTanggal(item.created_at)));
      $('pem-detail-isi').replaceChildren.apply($('pem-detail-isi'), isi);
      dialogDetail.showModal();
    } catch (err) {
      UI.toast(err.message, 'error');
    }
  }

  function bukaForm(item) {
    form.reset();
    UI.clearFormErrors(form);
    UI.hideAlert(formAlert);
    state.editId = item ? item.id : null;
    $('dlg-pem-judul').textContent = item ? 'Ubah peminjaman' : 'Ajukan peminjaman';
    $('pem-tanggal').min = hariIni();
    if (item) {
      form.elements.lab_id.value = String(item.lab_id);
      form.elements.tanggal.value = String(item.tanggal).slice(0, 10);
      form.elements.jam_mulai.value = String(item.jam_mulai).slice(0, 5);
      form.elements.jam_selesai.value = String(item.jam_selesai).slice(0, 5);
      form.elements.keperluan.value = item.keperluan || '';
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
      tanggal: form.elements.tanggal.value,
      jam_mulai: form.elements.jam_mulai.value,
      jam_selesai: form.elements.jam_selesai.value,
      keperluan: form.elements.keperluan.value
    };

    var button = $('pem-simpan');
    UI.setLoading(button, true, 'Menyimpan...');
    try {
      if (state.editId) await Api.put('/api/peminjaman/' + state.editId, body);
      else await Api.post('/api/peminjaman', body);
      dialogForm.close();
      UI.toast(state.editId ? 'Peminjaman diubah.' : 'Peminjaman berhasil diajukan.', 'ok');
      muat();
    } catch (err) {
      if (err.status === 422 && err.errors) {
        var sisa = UI.showFormErrors(form, err.errors);
        if (sisa.length) UI.showAlert(formAlert, sisa.join(' '));
      } else {
        // termasuk 409 (jadwal bentrok) dan 403
        UI.showAlert(formAlert, err.message);
      }
    } finally {
      UI.setLoading(button, false);
    }
  }

  function bukaStatus(item, statusBaru) {
    formStatus.reset();
    UI.clearFormErrors(formStatus);
    UI.hideAlert(statusAlert);
    state.statusId = item.id;
    state.statusBaru = statusBaru;
    $('dlg-status-judul').textContent = JUDUL_STATUS[statusBaru];
    $('status-ringkas').textContent = namaLab(item) + ', ' + UI.formatTanggal(item.tanggal) + ', ' +
      UI.formatJam(item.jam_mulai, item.jam_selesai) + '.';
    dialogStatus.showModal();
    formStatus.elements.catatan.focus();
  }

  async function simpanStatus(event) {
    event.preventDefault();
    UI.clearFormErrors(formStatus);
    UI.hideAlert(statusAlert);

    var button = $('status-simpan');
    UI.setLoading(button, true, 'Menyimpan...');
    try {
      await Api.patch('/api/peminjaman/' + state.statusId + '/status', {
        status: state.statusBaru,
        catatan: formStatus.elements.catatan.value
      });
      dialogStatus.close();
      UI.toast('Status peminjaman diperbarui.', 'ok');
      muat();
    } catch (err) {
      if (err.status === 422 && err.errors) {
        var sisa = UI.showFormErrors(formStatus, err.errors);
        if (sisa.length) UI.showAlert(statusAlert, sisa.join(' '));
      } else {
        UI.showAlert(statusAlert, err.message); // mis. 409 jadwal bentrok
      }
    } finally {
      UI.setLoading(button, false);
    }
  }

  async function hapus(item, pembatalan) {
    var yakin = await UI.confirm({
      judul: pembatalan ? 'Batalkan pengajuan?' : 'Hapus peminjaman?',
      pesan: 'Peminjaman ' + namaLab(item) + ' pada ' + UI.formatTanggal(item.tanggal) + ' akan ' +
        (pembatalan ? 'dibatalkan.' : 'dihapus.'),
      aksi: pembatalan ? 'Batalkan pengajuan' : 'Hapus',
      batal: 'Kembali',
      bahaya: true
    });
    if (!yakin) return;
    try {
      await Api.del('/api/peminjaman/' + item.id);
      UI.toast(pembatalan ? 'Pengajuan dibatalkan.' : 'Peminjaman dihapus.', 'ok');
      muat();
    } catch (err) {
      UI.toast(err.message, 'error');
    }
  }

  // ----- inisialisasi -----
  if (admin) {
    $('pem-kolom-pemohon').hidden = false;
    $('pem-judul').textContent = 'Kelola Peminjaman';
  }
  $('pem-status-filter').value = state.status;

  $('pem-tambah').addEventListener('click', function () { bukaForm(null); });
  form.addEventListener('submit', simpan);
  formStatus.addEventListener('submit', simpanStatus);
  document.querySelectorAll('[data-tutup]').forEach(function (button) {
    button.addEventListener('click', function () { button.closest('dialog').close(); });
  });
  $('pem-cari').addEventListener('submit', function (event) {
    event.preventDefault();
    state.status = $('pem-status-filter').value;
    state.labId = $('pem-lab-filter').value;
    state.tanggal = $('pem-tanggal-filter').value;
    state.page = 1;
    muat();
  });
  $('pem-reset').addEventListener('click', function () {
    $('pem-status-filter').value = '';
    $('pem-lab-filter').value = '';
    $('pem-tanggal-filter').value = '';
    state.status = state.labId = state.tanggal = '';
    state.page = 1;
    muat();
  });

  muatLab().then(muat);
})();
