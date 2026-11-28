(function () {
  function ApiError(status, pesan, errors) {
    var err = new Error(pesan);
    err.name = 'ApiError';
    err.status = status;
    err.errors = errors || null;
    return err;
  }

  function buildUrl(path, params) {
    var base = String(window.APP_CONFIG.API_URL || '').replace(/\/+$/, '');
    if (!base) throw ApiError(0, 'Alamat API belum diatur di js/config.js.');

    var url = new URL(base + path);
    Object.keys(params || {}).forEach(function (key) {
      var value = params[key];
      if (value !== undefined && value !== null && value !== '') url.searchParams.set(key, value);
    });
    return url.toString();
  }

  async function request(method, path, options) {
    var opts = options || {};
    var useAuth = opts.auth !== false;
    var headers = { Accept: 'application/json' };

    var token = useAuth ? Auth.getToken() : null;
    if (token) headers.Authorization = 'Bearer ' + token;

    var init = { method: method, headers: headers };
    if (opts.body !== undefined) {
      headers['Content-Type'] = 'application/json';
      init.body = JSON.stringify(opts.body);
    }

    var url = buildUrl(path, opts.params);
    var res;
    try {
      res = await fetch(url, init);
    } catch (e) {
      throw ApiError(0, 'Tidak dapat terhubung ke server. Periksa koneksi Anda.');
    }

    var payload = null;
    try {
      payload = await res.json();
    } catch (e) {
      payload = null;
    }
    if (res.ok) return payload;

    // Login memakai auth:false, jadi 401 di sana berarti kredensial salah, bukan sesi habis.
    if (res.status === 401 && useAuth) Auth.expire();

    throw ApiError(
      res.status,
      (payload && payload.pesan) || 'Terjadi kesalahan pada server.',
      payload && payload.errors
    );
  }

  window.Api = {
    get: function (path, params) {
      return request('GET', path, { params: params });
    },
    post: function (path, body, opts) {
      return request('POST', path, Object.assign({ body: body }, opts));
    },
    put: function (path, body, opts) {
      return request('PUT', path, Object.assign({ body: body }, opts));
    },
    patch: function (path, body, opts) {
      return request('PATCH', path, Object.assign({ body: body }, opts));
    },
    del: function (path) {
      return request('DELETE', path);
    }
  };
})();
