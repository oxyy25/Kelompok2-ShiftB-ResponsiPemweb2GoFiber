(function () {
  var STATUS_LABEL = {
    menunggu: 'Menunggu',
    disetujui: 'Disetujui',
    ditolak: 'Ditolak',
    selesai: 'Selesai'
  };

  function append(node, child) {
    if (child === null || child === undefined || child === false) return;
    if (Array.isArray(child)) {
      child.forEach(function (item) {
        append(node, item);
      });
      return;
    }
    node.append(child);
  }

  // Semua teks masuk lewat node teks, jadi data dari server tidak pernah dibaca sebagai HTML.
  function el(tag, attrs) {
    var node = document.createElement(tag);
    Object.keys(attrs || {}).forEach(function (key) {
      var value = attrs[key];
      if (value === false || value === null || value === undefined) return;
      if (key === 'class') node.className = value;
      else if (key.slice(0, 2) === 'on' && typeof value === 'function') node.addEventListener(key.slice(2), value);
      else node.setAttribute(key, value === true ? '' : value);
    });
    for (var i = 2; i < arguments.length; i++) append(node, arguments[i]);
    return node;
  }

  var region = null;
  var TOAST_PREFIX = { ok: 'Berhasil', error: 'Gagal', info: 'Info' };

  function toastRegion() {
    if (!region) {
      region = el('div', { class: 'toast-region', 'aria-live': 'polite' });
      document.body.append(region);
    }
    return region;
  }

  function toast(message, type) {
    var kind = TOAST_PREFIX[type] ? type : 'info';
    var node = el('div', { class: 'toast toast-' + kind, role: kind === 'error' ? 'alert' : null });
    var close = el('button', { type: 'button', 'aria-label': 'Tutup pesan' }, 'Tutup');
    var timer = setTimeout(remove, 6000);

    function remove() {
      clearTimeout(timer);
      node.remove();
    }

    close.addEventListener('click', remove);
    node.append(el('p', null, el('strong', null, TOAST_PREFIX[kind] + ': '), message), close);
    toastRegion().append(node);
  }

  function showAlert(node, message, kind) {
    node.textContent = message;
    node.className = 'form-alert is-' + (kind || 'error');
    node.hidden = false;
  }

  function hideAlert(node) {
    node.hidden = true;
    node.textContent = '';
  }

  function setLoading(button, on, label) {
    if (on) {
      button.dataset.label = button.textContent;
      button.disabled = true;
      button.setAttribute('aria-busy', 'true');
      if (label) button.textContent = label;
      return;
    }
    button.disabled = false;
    button.removeAttribute('aria-busy');
    if (button.dataset.label) button.textContent = button.dataset.label;
  }

  function clearFormErrors(form) {
    form.querySelectorAll('[data-error-for]').forEach(function (node) {
      node.textContent = '';
    });
    form.querySelectorAll('[aria-invalid]').forEach(function (node) {
      node.removeAttribute('aria-invalid');
    });
  }

  function sentence(text) {
    return text.charAt(0).toUpperCase() + text.slice(1);
  }

  // Mengembalikan pesan yang tidak punya kolom tujuan, supaya pemanggil bisa menampilkannya di alert.
  function showFormErrors(form, errors) {
    var unmatched = [];
    Object.keys(errors).forEach(function (field) {
      var target = form.querySelector('[data-error-for="' + CSS.escape(field) + '"]');
      var input = form.elements[field];
      if (!target) {
        unmatched.push(sentence(errors[field]));
        return;
      }
      target.textContent = sentence(errors[field]);
      if (input) input.setAttribute('aria-invalid', 'true');
    });
    var first = form.querySelector('[aria-invalid="true"]');
    if (first) first.focus();
    return unmatched;
  }

  function confirmDialog(opts) {
    return new Promise(function (resolve) {
      var accepted = false;
      var cancel = el('button', { type: 'button', class: 'btn btn-secondary' }, opts.batal || 'Batal');
      var ok = el(
        'button',
        { type: 'button', class: 'btn ' + (opts.bahaya ? 'btn-danger' : 'btn-primary') },
        opts.aksi || 'Lanjutkan'
      );
      var dialog = el(
        'dialog',
        { 'aria-labelledby': 'dlg-konfirmasi-judul' },
        el(
          'div',
          { class: 'dialog-body' },
          el('h2', { id: 'dlg-konfirmasi-judul' }, opts.judul),
          el('p', null, opts.pesan),
          el('div', { class: 'dialog-actions' }, cancel, ok)
        )
      );

      ok.addEventListener('click', function () {
        accepted = true;
        dialog.close();
      });
      cancel.addEventListener('click', function () {
        dialog.close();
      });
      dialog.addEventListener('close', function () {
        dialog.remove();
        resolve(accepted);
      });

      document.body.append(dialog);
      dialog.showModal();
      cancel.focus();
    });
  }

  function renderPagination(container, meta, onChange) {
    container.replaceChildren();
    if (!meta || meta.total_halaman <= 1) return;

    var prev = el('button', { type: 'button', class: 'btn btn-secondary', disabled: meta.page <= 1 }, 'Sebelumnya');
    var next = el(
      'button',
      { type: 'button', class: 'btn btn-secondary', disabled: meta.page >= meta.total_halaman },
      'Berikutnya'
    );
    prev.addEventListener('click', function () {
      onChange(meta.page - 1);
    });
    next.addEventListener('click', function () {
      onChange(meta.page + 1);
    });

    container.append(
      el('p', { class: 'num' }, 'Halaman ' + meta.page + ' dari ' + meta.total_halaman + ' (' + meta.total + ' data)'),
      el('div', { class: 'pagination-actions' }, prev, next)
    );
  }

  function formatTanggal(value) {
    var match = /^(\d{4})-(\d{2})-(\d{2})/.exec(String(value || ''));
    if (!match) return value ? String(value) : '';
    var date = new Date(Number(match[1]), Number(match[2]) - 1, Number(match[3]));
    return new Intl.DateTimeFormat('id-ID', {
      weekday: 'short',
      day: 'numeric',
      month: 'short',
      year: 'numeric'
    }).format(date);
  }

  function formatJam(mulai, selesai) {
    return String(mulai || '').slice(0, 5) + '-' + String(selesai || '').slice(0, 5);
  }

  function statusChip(status) {
    return el('span', { class: 'chip chip-' + status }, STATUS_LABEL[status] || status);
  }

  window.UI = {
    STATUS_LABEL: STATUS_LABEL,
    el: el,
    toast: toast,
    showAlert: showAlert,
    hideAlert: hideAlert,
    setLoading: setLoading,
    clearFormErrors: clearFormErrors,
    showFormErrors: showFormErrors,
    confirm: confirmDialog,
    renderPagination: renderPagination,
    formatTanggal: formatTanggal,
    formatJam: formatJam,
    statusChip: statusChip
  };
})();
