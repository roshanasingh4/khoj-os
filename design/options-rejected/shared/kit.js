// Shared helpers for the static mockups: an icon sprite and a placeholder QR code.
// Each option styles the icons itself (stroke width, colour, fill).
(function () {
  const icons = {
    wifi: '<path d="M2.5 9a14 14 0 0 1 19 0"/><path d="M5.5 12.4a9.5 9.5 0 0 1 13 0"/><path d="M8.6 15.7a5 5 0 0 1 6.8 0"/><circle cx="12" cy="19" r="1.1" class="fill"/>',
    volume: '<path d="M4 9.5h3.5L12 5.5v13l-4.5-4H4z"/><path d="M15.5 9a4.2 4.2 0 0 1 0 6"/><path d="M18 6.5a8 8 0 0 1 0 11"/>',
    power: '<path d="M12 3.5v8"/><path d="M7 6.5a7.5 7.5 0 1 0 10 0"/>',
    battery: '<rect x="2.5" y="7" width="17" height="10" rx="2.2"/><path d="M21.5 10.5v3"/><rect x="4.6" y="9.1" width="9.6" height="5.8" rx="1" class="fill"/>',
    book: '<path d="M12 6.5C10 5 7 4.5 3.5 5v13c3.5-.5 6.5 0 8.5 1.5 2-1.5 5-2 8.5-1.5V5C17 4.5 14 5 12 6.5z"/><path d="M12 6.5v13"/>',
    ask: '<path d="M4 5.5h16v10.5H11l-4.5 3.5V16H4z"/><path d="M9.8 9.3a2.3 2.3 0 1 1 3.2 2.1c-.6.3-1 .8-1 1.4"/><circle cx="12" cy="14.2" r=".5" class="fill"/>',
    wiki: '<circle cx="12" cy="12" r="8.5"/><path d="M3.5 12h17"/><path d="M12 3.5c2.5 2.6 3.6 5.4 3.6 8.5s-1.1 5.9-3.6 8.5c-2.5-2.6-3.6-5.4-3.6-8.5S9.5 6.1 12 3.5z"/>',
    code: '<path d="M8.5 7.5L4 12l4.5 4.5"/><path d="M15.5 7.5L20 12l-4.5 4.5"/><path d="M13.3 5.5l-2.6 13"/>',
    settings: '<circle cx="12" cy="12" r="3"/><path d="M12 2.8v2.4M12 18.8v2.4M2.8 12h2.4M18.8 12h2.4M5.5 5.5l1.7 1.7M16.8 16.8l1.7 1.7M5.5 18.5l1.7-1.7M16.8 7.2l1.7-1.7"/><circle cx="12" cy="12" r="6.2"/>',
    lock: '<rect x="5" y="10.5" width="14" height="10" rx="2"/><path d="M8 10.5V7.8a4 4 0 0 1 8 0v2.7"/><circle cx="12" cy="15.5" r="1.2" class="fill"/>',
    phone: '<rect x="7" y="2.8" width="10" height="18.4" rx="2.2"/><path d="M10.5 18h3"/>',
    moon: '<path d="M19 14.5A7.5 7.5 0 0 1 9.5 5a7.5 7.5 0 1 0 9.5 9.5z"/>',
    check: '<path d="M5 12.5l4.5 4.5L19 7.5"/>',
    search: '<circle cx="10.5" cy="10.5" r="6"/><path d="M15 15l5 5"/>',
    play: '<path d="M8 5.5v13l10-6.5z"/>',
    chevron: '<path d="M9.5 6l6 6-6 6"/>',
    clock: '<circle cx="12" cy="12" r="8.5"/><path d="M12 7.5V12l3 2"/>',
  };
  let sprite = '<svg xmlns="http://www.w3.org/2000/svg" style="display:none">';
  for (const [k, v] of Object.entries(icons)) {
    sprite += `<symbol id="i-${k}" viewBox="0 0 24 24">${v}</symbol>`;
  }
  sprite += '</svg>';
  document.body.insertAdjacentHTML('afterbegin', sprite);

  // <i data-icon="wifi"></i> becomes an inline svg using the sprite.
  for (const el of document.querySelectorAll('[data-icon]')) {
    el.innerHTML = `<svg class="ic" viewBox="0 0 24 24" aria-hidden="true"><use href="#i-${el.dataset.icon}"/></svg>`;
  }

  // Placeholder QR code: real finder and timing patterns, seeded noise for data.
  for (const el of document.querySelectorAll('[data-qr]')) {
    const n = 29;
    let seed = 7919;
    const rnd = () => ((seed = (seed * 16807) % 2147483647) / 2147483647);
    const on = [];
    const finder = (x, y) => {
      for (let i = -1; i <= 7; i++) for (let j = -1; j <= 7; j++) {
        const X = x + i, Y = y + j;
        if (X < 0 || Y < 0 || X >= n || Y >= n) continue;
        const ring = Math.max(Math.abs(i - 3), Math.abs(j - 3));
        on[Y * n + X] = ring === 3 || ring <= 1 ? 1 : 0;
      }
    };
    finder(0, 0); finder(n - 7, 0); finder(0, n - 7);
    for (let i = 8; i < n - 8; i++) { on[6 * n + i] = i % 2 ? 0 : 1; on[i * n + 6] = i % 2 ? 0 : 1; }
    // alignment pattern
    for (let i = -2; i <= 2; i++) for (let j = -2; j <= 2; j++) {
      const r = Math.max(Math.abs(i), Math.abs(j));
      on[(22 + j) * n + 22 + i] = r === 1 ? 0 : 1;
    }
    let rects = '';
    for (let y = 0; y < n; y++) for (let x = 0; x < n; x++) {
      const k = y * n + x;
      if (on[k] === undefined) on[k] = rnd() > 0.52 ? 1 : 0;
      if (on[k]) rects += `<rect x="${x}" y="${y}" width="1.02" height="1.02"/>`;
    }
    el.innerHTML = `<svg viewBox="-2 -2 ${n + 4} ${n + 4}" shape-rendering="crispEdges" aria-label="QR code"><rect x="-2" y="-2" width="${n + 4}" height="${n + 4}" class="qr-bg"/><g class="qr-fg">${rects}</g></svg>`;
  }
})();
