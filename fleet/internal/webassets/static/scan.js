// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Scans a school's QR code sequence with the camera (where the browser has
// BarcodeDetector) into the text box, and sends the form when every code is
// in. The page promises nothing about the camera until this script finds it
// works: without it (iOS Safari, Firefox), it says what to do instead.
(function () {
  'use strict';
  document.documentElement.classList.add('js');
  var btn = document.getElementById('scan');
  var box = document.getElementById('frames');
  var video = document.getElementById('cam');
  var count = document.getElementById('scan-count');
  if (!btn || !box || !video) return;
  var hintPaste = document.getElementById('hint-paste');
  var hintScan = document.getElementById('hint-scan');
  var noscan = document.getElementById('noscan');
  function unsupported() {
    btn.hidden = true;
    if (hintScan) hintScan.hidden = true;
    if (hintPaste) hintPaste.hidden = true;
    if (noscan) noscan.hidden = false;
  }
  if (!('BarcodeDetector' in window) || !navigator.mediaDevices || !navigator.mediaDevices.getUserMedia) { unsupported(); return; }
  btn.hidden = false;
  if (hintScan) hintScan.hidden = false;
  if (hintPaste) hintPaste.hidden = true;
  var label = btn.textContent, stream = null, timer = null, seen = {}, total = 0;
  var detector = new window.BarcodeDetector({ formats: ['qr_code'] });

  function show() {
    var n = Object.keys(seen).length;
    count.textContent = count.dataset.template.replace('{n}', n).replace('{total}', total || '?');
  }
  function stop() {
    if (timer) clearInterval(timer);
    timer = null;
    if (stream) stream.getTracks().forEach(function (t) { t.stop(); });
    stream = null;
    video.parentElement.hidden = true;
    btn.textContent = label;
  }
  function add(text) {
    var m = /^KF1\/([0-9A-F]{8})\/(\d+)\/(\d+)\//i.exec(text.trim());
    if (!m || seen[m[2]]) return;
    seen[m[2]] = text.trim();
    total = parseInt(m[3], 10);
    var keys = Object.keys(seen).sort(function (a, b) { return a - b; });
    box.value = keys.map(function (k) { return seen[k]; }).join('\n');
    show();
    if (keys.length === total) { stop(); document.getElementById('qrform').requestSubmit(); }
  }
  btn.addEventListener('click', function () {
    if (stream) { stop(); return; }
    navigator.mediaDevices.getUserMedia({ video: { facingMode: 'environment' }, audio: false }).then(function (s) {
      stream = s;
      video.srcObject = s;
      video.parentElement.hidden = false;
      video.play();
      btn.textContent = btn.dataset.stop;
      show();
      timer = setInterval(function () {
        if (video.readyState < 2) return;
        detector.detect(video).then(function (codes) {
          codes.forEach(function (c) { add(c.rawValue); });
        }).catch(function () {});
      }, 150);
    }).catch(function () { unsupported(); });
  });
})();
