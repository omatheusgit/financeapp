// Picks the Framework7 stylesheet for the text direction. Kept as a separate file (not inline in mobile.html)
// so the Content-Security-Policy can forbid inline scripts.
(function () {
    var link = document.getElementById('framework7-css');

    if (location.search.indexOf('rtl') >= 0) {
        document.querySelector('html').setAttribute('dir', 'rtl');
        link.href = link.getAttribute('data-rtl-href');
    } else {
        document.querySelector('html').removeAttribute('dir');
        link.href = link.getAttribute('data-ltr-href');
    }
})();
