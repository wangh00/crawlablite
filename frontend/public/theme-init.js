// Runs before the app/styles: restore only the appearance preference, never auth.
(function () {
  var theme = 'light';
  try { if (localStorage.getItem('crawlablite.ui.theme') === 'dark') theme = 'dark'; } catch (_) {}
  document.documentElement.dataset.theme = theme;
  document.documentElement.style.colorScheme = theme;
})();
