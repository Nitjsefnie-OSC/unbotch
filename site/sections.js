// Tabs, Copy buttons and the 30-project grid. Without JS every panel shows, one after another.
// The install steps' own tabs, and the visitor's system (data-os on <html>), come from download.js.
(function () {
  'use strict';
  var d = document;
  var $$ = function (s, el) { return Array.prototype.slice.call((el || d).querySelectorAll(s)); };

  // ---------- tabs ----------
  $$('[data-tabs]').forEach(function (list) {
    var tabs = $$('.tab', list);
    function pick(tab, focus) {
      tabs.forEach(function (t) {
        var on = t === tab, panel = d.getElementById(t.getAttribute('aria-controls'));
        t.setAttribute('aria-selected', on ? 'true' : 'false');
        t.tabIndex = on ? 0 : -1;
        panel.hidden = !on;
        panel.setAttribute('data-tabbed', '');
      });
      if (focus) tab.focus();
    }
    tabs.forEach(function (t, i) {
      t.addEventListener('click', function () { pick(t); });
      t.addEventListener('keydown', function (e) {
        var n = { ArrowRight: i + 1, ArrowLeft: i - 1, Home: 0, End: tabs.length - 1 }[e.key];
        if (n === undefined) return;
        e.preventDefault();
        pick(tabs[(n + tabs.length) % tabs.length], true);
      });
    });
    var scoop = d.documentElement.getAttribute('data-os') === 'win' && list.querySelector('#t-scoop');
    pick(scoop || tabs[0]);
    list.hidden = false;
  });

  // ---------- copy ----------
  var msg = d.getElementById('copied');
  $$('[data-copy]').forEach(function (btn) {
    var code = btn.parentNode.querySelector('code'), label = btn.firstChild, timer;
    function say(short, long) {
      label.nodeValue = short; msg.textContent = long;
      clearTimeout(timer);
      timer = setTimeout(function () { label.nodeValue = 'Copy'; msg.textContent = ''; }, 2000);
    }
    function select() {
      var r = d.createRange(), s = getSelection();
      r.selectNodeContents(code); s.removeAllRanges(); s.addRange(r);
      say('Selected', 'Selected: press Ctrl+C (or Cmd+C) to copy.');
    }
    btn.hidden = false;
    btn.addEventListener('click', function () {
      if (navigator.clipboard && window.isSecureContext) navigator.clipboard.writeText(code.textContent).then(function () { say('Copied', 'Copied'); }, select);
      else select();
    });
  });

  // ---------- the 30 projects (from docs/scores/scan-scores.md) ----------
  var tray = d.getElementById('tray'), info = d.getElementById('tray-info'), parts = $$('.part', tray);
  tray.setAttribute('data-live', '');
  function cols() { return getComputedStyle(tray).gridTemplateColumns.split(' ').length; }
  parts.forEach(function (b, i) {
    var lab = b.getAttribute('aria-label'), k = lab.lastIndexOf(': '), why = b.getAttribute('data-why');
    function show() {
      parts.forEach(function (x) { x.setAttribute('aria-pressed', x === b ? 'true' : 'false'); });
      var n = d.createElement('b');
      n.textContent = lab.slice(0, k);
      info.textContent = '';
      info.appendChild(n);
      info.appendChild(d.createTextNode(' (set ' + b.getAttribute('data-set') + '): ' + lab.slice(k + 2) + (why ? '. ' + why + '.' : '.')));
    }
    b.addEventListener('click', show);
    b.addEventListener('mouseenter', show);
    // One Tab stop for the whole grid; arrow keys move between squares.
    b.tabIndex = i ? -1 : 0;
    b.addEventListener('focus', function () { parts.forEach(function (x) { x.tabIndex = x === b ? 0 : -1; }); show(); });
    b.addEventListener('keydown', function (e) {
      var n = { ArrowRight: 1, ArrowLeft: -1, ArrowDown: cols(), ArrowUp: -cols(), Home: -i, End: parts.length - 1 - i }[e.key];
      if (n === undefined) return;
      e.preventDefault();
      if (parts[i + n]) parts[i + n].focus();
    });
  });
})();
