
(function () {
  function pad(n) { return n < 10 ? '0' + n : n; }

  function formatDate(d) {
    return pad(d.getDate()) + '-' + pad(d.getMonth() + 1) + '-' + d.getFullYear() + ' ' +
      pad(d.getHours()) + ':' + pad(d.getMinutes()) + ':' + pad(d.getSeconds());
  }

  function updateTime() {
    const el = document.getElementById('current-time') || document.querySelector('[data-time]');
    const formatted = formatDate(new Date());
    if (el) {
      el.textContent = formatted;
    } else {
      console.log(formatted);
    }
  }
  updateTime();
  setInterval(updateTime, 1000);
})();


