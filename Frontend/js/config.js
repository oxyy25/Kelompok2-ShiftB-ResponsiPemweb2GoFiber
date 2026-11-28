(function () {
  var host = window.location.hostname;
  var isLocal = host === 'localhost' || host === '127.0.0.1';

  var PRODUCTION_API_URL = 'http://localhost:5500';

  window.APP_CONFIG = {
    API_URL: isLocal ? 'http://localhost:3000' : PRODUCTION_API_URL
  };
})();
