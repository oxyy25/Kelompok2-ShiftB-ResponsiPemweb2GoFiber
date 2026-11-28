(function () {
  var KEY_TOKEN = 'labbooking.token';
  var KEY_USER = 'labbooking.user';
  var KEY_EXPIRES = 'labbooking.expires';

  function read(key) {
    try {
      return window.localStorage.getItem(key);
    } catch (e) {
      return null;
    }
  }

  function write(key, value) {
    try {
      window.localStorage.setItem(key, value);
    } catch (e) {
      // Penyimpanan diblokir browser; sesi hanya bertahan sampai halaman dimuat ulang.
    }
  }

  function drop(key) {
    try {
      window.localStorage.removeItem(key);
    } catch (e) {
      return;
    }
  }

  function clear() {
    drop(KEY_TOKEN);
    drop(KEY_USER);
    drop(KEY_EXPIRES);
  }

  function getUser() {
    try {
      return JSON.parse(read(KEY_USER));
    } catch (e) {
      return null;
    }
  }

  function isLoggedIn() {
    var token = read(KEY_TOKEN);
    if (!token) return false;
    var expires = Date.parse(read(KEY_EXPIRES));
    return !isNaN(expires) && Date.now() < expires;
  }

  function goToLogin(reason) {
    window.location.replace('login.html' + (reason ? '?sesi=' + reason : ''));
  }

  var Auth = {
    getToken: function () {
      return read(KEY_TOKEN);
    },
    getUser: getUser,
    isLoggedIn: isLoggedIn,

    setSession: function (data) {
      write(KEY_TOKEN, data.token);
      write(KEY_EXPIRES, data.expires_at);
      write(KEY_USER, JSON.stringify(data.user));
    },

    updateUser: function (user) {
      write(KEY_USER, JSON.stringify(user));
    },

    hasRole: function (role) {
      var user = getUser();
      return !!user && user.role === role;
    },

    isAdmin: function () {
      return Auth.hasRole('admin');
    },

    expire: function () {
      clear();
      goToLogin('habis');
    },

    logout: function () {
      clear();
      goToLogin('keluar');
    },

    requireLogin: function () {
      if (isLoggedIn()) return true;
      var hadToken = !!read(KEY_TOKEN);
      clear();
      goToLogin(hadToken ? 'habis' : '');
      return false;
    },

    requireRole: function (role) {
      if (!Auth.requireLogin()) return false;
      if (Auth.hasRole(role)) return true;
      window.location.replace('dashboard.html');
      return false;
    },

    redirectIfLoggedIn: function () {
      if (!isLoggedIn()) return false;
      window.location.replace('dashboard.html');
      return true;
    }
  };

  window.Auth = Auth;
})();
