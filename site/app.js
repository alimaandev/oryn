(() => {
  'use strict';

  const reduceMotion = window.matchMedia('(prefers-reduced-motion: reduce)').matches;

  /* ------------------------------------------------ reveal on scroll */
  const reveals = document.querySelectorAll('.reveal');
  if ('IntersectionObserver' in window && !reduceMotion) {
    const io = new IntersectionObserver(
      (entries) => {
        for (const entry of entries) {
          if (entry.isIntersecting) {
            entry.target.classList.add('in');
            io.unobserve(entry.target);
          }
        }
      },
      { threshold: 0.1, rootMargin: '0px 0px -36px 0px' }
    );
    reveals.forEach((el) => io.observe(el));
  } else {
    reveals.forEach((el) => el.classList.add('in'));
  }

  /* ------------------------------------------------ star field */
  const starsEl = document.getElementById('stars');
  if (starsEl && !reduceMotion) {
    const palette = ['#fff6e9', '#ffd166', '#7cc6f2', '#c7a6f5', '#ff9fb2'];
    const frag = document.createDocumentFragment();
    for (let i = 0; i < 44; i++) {
      const dot = document.createElement('span');
      dot.className = 'star';
      const size = Math.random() < 0.74 ? 2 : 3;
      dot.style.cssText =
        'left:' + (Math.random() * 100).toFixed(2) + '%;' +
        'top:' + (Math.random() * 100).toFixed(2) + '%;' +
        'width:' + size + 'px;height:' + size + 'px;' +
        '--c:' + palette[i % palette.length] + ';' +
        '--dur:' + (2.8 + Math.random() * 4.2).toFixed(2) + 's;' +
        '--delay:' + (-Math.random() * 7).toFixed(2) + 's;';
      frag.appendChild(dot);
    }
    starsEl.appendChild(frag);
  }

  /* ------------------------------------------------ sticky nav state */
  const nav = document.querySelector('.nav');
  if (nav) {
    const syncNav = () => nav.classList.toggle('scrolled', window.scrollY > 12);
    syncNav();
    window.addEventListener('scroll', syncNav, { passive: true });
  }

  /* ------------------------------------------------ copy buttons */
  const copyText = async (text) => {
    if (navigator.clipboard && window.isSecureContext) {
      await navigator.clipboard.writeText(text);
      return;
    }
    const ta = document.createElement('textarea');
    ta.value = text;
    ta.setAttribute('readonly', '');
    ta.style.position = 'fixed';
    ta.style.opacity = '0';
    document.body.appendChild(ta);
    ta.select();
    try {
      document.execCommand('copy');
    } finally {
      ta.remove();
    }
  };

  document.querySelectorAll('[data-copy], [data-copy-target]').forEach((btn) => {
    btn.addEventListener('click', async () => {
      let text = btn.getAttribute('data-copy');
      if (!text) {
        const target = document.querySelector(btn.getAttribute('data-copy-target'));
        text = target ? target.innerText : '';
      }
      if (!text) return;
      try {
        await copyText(text);
        const label = btn.querySelector('span');
        if (!btn.dataset.label && label) btn.dataset.label = label.textContent;
        btn.classList.add('copied');
        if (label) label.textContent = 'Copied!';
        clearTimeout(btn._copyTimer);
        btn._copyTimer = setTimeout(() => {
          btn.classList.remove('copied');
          if (label) label.textContent = btn.dataset.label || 'Copy';
        }, 1800);
      } catch (err) {
        /* clipboard unavailable — leave the command selectable */
      }
    });
  });

  /* ------------------------------------------------ FAQ: one open at a time */
  const faqItems = Array.from(document.querySelectorAll('.faq details'));
  faqItems.forEach((item) => {
    item.addEventListener('toggle', () => {
      if (item.open) {
        faqItems.forEach((other) => {
          if (other !== item) other.open = false;
        });
      }
    });
  });

  /* ------------------------------------------------ lightbox */
  const dialog = document.getElementById('lightbox');
  const triggers = document.querySelectorAll('[data-lightbox]');
  if (dialog && typeof dialog.showModal === 'function' && triggers.length) {
    const img = document.getElementById('lb-img');
    const cap = document.getElementById('lb-cap');
    const closeBtn = dialog.querySelector('.lb-close');

    triggers.forEach((link) => {
      link.addEventListener('click', (event) => {
        event.preventDefault();
        const thumb = link.querySelector('img');
        img.src = link.getAttribute('href');
        img.alt = thumb ? thumb.alt : '';
        cap.textContent = link.getAttribute('data-caption') || '';
        dialog.showModal();
        document.body.style.overflow = 'hidden';
      });
    });

    closeBtn.addEventListener('click', () => dialog.close());
    dialog.addEventListener('click', (event) => {
      if (event.target === dialog) dialog.close();
    });
    dialog.addEventListener('close', () => {
      document.body.style.overflow = '';
      img.removeAttribute('src');
    });
  }

  /* ------------------------------------------------ calm video for reduced motion */
  const video = document.querySelector('.demo-video');
  if (video) {
    if (reduceMotion) {
      video.removeAttribute('autoplay');
      video.setAttribute('controls', '');
      video.pause();
    } else {
      const tryPlay = () => {
        const p = video.play();
        if (p && typeof p.catch === 'function') p.catch(() => {});
      };
      tryPlay();
    }
  }
})();
