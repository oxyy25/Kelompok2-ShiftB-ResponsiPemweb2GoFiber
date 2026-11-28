(function () {
  // Tambahkan satu baris per halaman baru. Halaman milik anggota lain aktif setelah file-nya di-merge.
  var NAV_ITEMS = [
    { href: 'dashboard.html', label: 'Dashboard' },
    { href: 'lab.html', label: 'Lab' },
    { href: 'alat.html', label: 'Alat' },
    { href: 'peminjaman.html', label: 'Peminjaman' }
  ];

  var ROLE_LABEL = { admin: 'Admin (laboran)', mahasiswa: 'Mahasiswa' };

  function currentPage() {
    return window.location.pathname.split('/').pop() || 'index.html';
  }

  function render() {
    var host = document.getElementById('navbar');
    if (!host || !Auth.isLoggedIn()) return;

    var user = Auth.getUser() || {};
    var page = currentPage();

    var toggle = UI.el(
      'button',
      { type: 'button', class: 'btn btn-secondary nav-toggle', 'aria-expanded': 'false', 'aria-controls': 'nav-menu' },
      'Menu'
    );

    var links = NAV_ITEMS.map(function (item) {
      return UI.el(
        'li',
        null,
        UI.el(
          'a',
          { class: 'nav-link', href: item.href, 'aria-current': item.href === page ? 'page' : null },
          item.label
        )
      );
    });

    var logout = UI.el('button', { type: 'button', class: 'btn btn-secondary' }, 'Keluar');
    var menu = UI.el(
      'nav',
      { id: 'nav-menu', class: 'nav', 'aria-label': 'Utama' },
      UI.el('ul', { class: 'nav-list' }, links),
      UI.el(
        'div',
        { class: 'nav-user' },
        UI.el(
          'p',
          { class: 'nav-user-info' },
          UI.el('span', { class: 'nav-user-name' }, user.nama || 'Pengguna'),
          UI.el('span', { class: 'nav-user-role' }, ROLE_LABEL[user.role] || '')
        ),
        logout
      )
    );

    function setOpen(open) {
      menu.classList.toggle('is-open', open);
      toggle.setAttribute('aria-expanded', open ? 'true' : 'false');
    }

    toggle.addEventListener('click', function () {
      setOpen(!menu.classList.contains('is-open'));
    });
    logout.addEventListener('click', function () {
      Auth.logout();
    });
    host.addEventListener('keydown', function (event) {
      if (event.key === 'Escape' && menu.classList.contains('is-open')) {
        setOpen(false);
        toggle.focus();
      }
    });

    host.className = 'site-header';
    host.replaceChildren(
      UI.el('div', { class: 'container nav-bar' }, UI.el('a', { class: 'brand', href: 'dashboard.html' }, 'Lab Booking'), toggle, menu)
    );
  }

  window.Navbar = { render: render };

  if (document.readyState === 'loading') document.addEventListener('DOMContentLoaded', render);
  else render();
})();
