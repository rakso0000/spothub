const API = 'http://localhost:8080';

function getToken() {
  try {
    const me = JSON.parse(localStorage.getItem('me'));
    return me ? me.token : null;
  } catch { return null; }
}

let activeFullscreenVideo = null;
let soundAllowed = false;
let isExitingFullscreen = false;

// Глушим все видео, кроме текущего
function pauseAllVideos(exceptVideo) {
  document.querySelectorAll('.clip-item video').forEach(v => {
    if (v !== exceptVideo) {
      v.pause();
      // Если звук уже был разрешен пользователем, НЕ мутим остальные
      if (!soundAllowed) {
        v.muted = true;
      }
    }
  });
}

async function loadClips() {
  const feed = document.getElementById('clipFeed');
  if (!feed) return;
  try {
    const headers = {};
    const token = getToken();
    if (token) headers['Authorization'] = `Bearer ${token}`;

    const res = await fetch(`${API}/api/clips`, { headers });
    const clips = await res.json();
    if (!clips.length) {
      feed.innerHTML = '<div class="clip-empty">Пока нет клипов</div>';
      return;
    }
    feed.innerHTML = clips.map(c => renderClip(c)).join('');
    initClipAutoplay();
    bindClipActions();

    // ===== Прокрутка к клипу по ?clip=ID =====
    const _urlClip = new URLSearchParams(location.search).get('clip');
    if (_urlClip) {
      const _scrollToClip = () => {
        const el = document.querySelector(`[data-clip-id="${_urlClip}"]`);
        const feed = document.getElementById('clipFeed');
        if (!el || !feed) return false;
        const elRect = el.getBoundingClientRect();
        const feedRect = feed.getBoundingClientRect();
        const target = feed.scrollTop + (elRect.top - feedRect.top) - feed.clientHeight / 2 + el.clientHeight / 2;
        feed.scrollTo({ top: target, behavior: 'smooth' });
        el.classList.add('clip-highlight');
        setTimeout(() => el.classList.remove('clip-highlight'), 2500);
        return true;
      };
      // несколько попыток, чтобы перекрыть перерисовку/наблюдатели
      let _attempt = 0;
      const _tryScroll = () => {
        if (_scrollToClip()) {
          // повторим ещё раз через 500мс на случай сброса
          setTimeout(_scrollToClip, 500);
        } else if (_attempt < 30) {
          _attempt++;
          setTimeout(_tryScroll, 100);
        }
      };
      _tryScroll();
    }


    
    
  } catch (e) {
    console.error('Ошибка загрузки клипов', e);
    feed.innerHTML = '<div class="clip-empty">Ошибка: ' + e.message + '</div>';
  }
}

function renderClip(c) {
  const author = c.author.display_name || c.author.nickname;
  const initial = author.charAt(0).toUpperCase();
  const avatar = c.author.avatar_url
    ? `<img src="${API}${c.author.avatar_url}" alt="${author}">`
    : `<span class="avatar-letter">${initial}</span>`;
  const title = c.title ? `<p class="clip-title">${escapeHtml(c.title)}</p>` : '';
  
  const meta = [];
  if (c.spot_title) meta.push('📍 <a href="index.html?spot=' + c.spot_id + '" class="spot-link">' + escapeHtml(c.spot_title) + '</a>');
  if (c.shot_date) meta.push('📅 ' + c.shot_date);
  const metaHtml = meta.length ? `<p class="clip-meta">${meta.join(' · ')}</p>` : '';
  
  const likedClass = c.liked_by_me ? 'liked' : '';

  return `
    <div class="clip-item" data-clip-id="${c.id}">
      <video src="${API}${c.video_url}" loop playsinline preload="metadata"></video>
      <div class="play-indicator" style="display:none;">▶</div>
      
      <div class="clip-overlay">
        <div class="clip-author">
          <div class="clip-avatar">${avatar}</div>
          <div>
            <a href="profile.html?nickname=${c.author.nickname}" class="clip-nick">@${c.author.nickname}</a>
            ${title}
            ${metaHtml}
          </div>
        </div>
        <div class="clip-actions">
          <button class="action-btn like-btn ${likedClass}" data-clip-id="${c.id}">
            ❤️ <span class="like-count">${c.likes_count}</span>
          </button>
          <button class="action-btn comment-btn" data-clip-id="${c.id}">
            💬 <span class="comment-count">${c.comments_count}</span>
          </button>
        </div>
      </div>

      <div class="custom-controls">
        <div class="progress-bar"><div class="progress-fill"></div></div>
      </div>
      <button class="fullscreen-btn" title="На весь экран">⛶</button>
    </div>
  `;
}

function escapeHtml(s) {
  return s.replace(/[&<>"']/g, m => ({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[m]));
}

let clipObserver = null;

function initClipAutoplay() {
  clipObserver = new IntersectionObserver((entries) => {
    // Если мы в фуллскрине, ничего не делаем (видео уже запущено)
    if (document.fullscreenElement) return;

    entries.forEach(entry => {
      const video = entry.target.querySelector('video');
      if (!video) return;
      if (isExitingFullscreen) return; // Игнорируем, пока выходим из фуллскрина

      if (entry.isIntersecting) {
        pauseAllVideos(video); // Глушим остальные
        if (soundAllowed) {
          video.muted = false; // Включаем звук, если пользователь уже разрешил
        }
        video.play().catch(() => {});
      } else {
        video.pause();
      }
    });
  }, { threshold: 0.6 });
  
  document.querySelectorAll('.clip-item').forEach(item => clipObserver.observe(item));
}

function bindClipActions() {
  // Лайки
  document.querySelectorAll('.like-btn').forEach(btn => {
    btn.addEventListener('click', async (e) => {
      e.stopPropagation();
      const token = getToken();
      if (!token) { alert('Войдите, чтобы лайкать'); return; }
      const clipId = btn.dataset.clipId;
      const liked = btn.classList.contains('liked');
      const method = liked ? 'DELETE' : 'POST';
      try {
        const res = await fetch(`${API}/api/clips/${clipId}/like`, {
          method,
          headers: { 'Authorization': `Bearer ${token}` }
        });
        const data = await res.json();
        btn.querySelector('.like-count').textContent = data.likes_count;
        btn.classList.toggle('liked', !liked);
      } catch (e) { console.error(e); }
    });
  });

  // Комментарии
  document.querySelectorAll('.comment-btn').forEach(btn => {
    btn.addEventListener('click', (e) => {
      e.stopPropagation();
      openComments(btn.dataset.clipId);
    });
  });

  // Кастомные контролы
  document.querySelectorAll('.clip-item').forEach(item => {
    const video = item.querySelector('video');
    const progressBar = item.querySelector('.progress-bar');
    const progressFill = item.querySelector('.progress-fill');
    const indicator = item.querySelector('.play-indicator');
    const fsBtn = item.querySelector('.fullscreen-btn');
    
    if (!video) return;

    // 1. Прогресс-бар
    video.addEventListener('timeupdate', () => {
      if (progressFill && video.duration) {
        const pct = (video.currentTime / video.duration) * 100;
        progressFill.style.width = pct + '%';
      }
    });

    // 2. Клик по видео - пауза/воспроизведение
    video.addEventListener('click', () => {
      if (video.paused) {
        pauseAllVideos(video);
        video.muted = false; // При клике включаем звук
        soundAllowed = true;
        video.play().catch(() => {});
        if (indicator) indicator.style.display = 'none';
      } else {
        video.pause();
        if (indicator) indicator.style.display = 'block';
      }
    });

    // 3. Перемотка
    if (progressBar) {
      progressBar.addEventListener('click', (e) => {
        const rect = progressBar.getBoundingClientRect();
        const pos = (e.clientX - rect.left) / rect.width;
        if (video.duration) {
          video.currentTime = pos * video.duration;
        }
        e.stopPropagation();
      });
    }

    // 4. Фуллскрин
    if (fsBtn) {
      fsBtn.addEventListener('click', (e) => {
        e.stopPropagation();
        
        // Если мы УЖЕ в фуллскрине — выходим
        if (document.fullscreenElement) {
          if (document.exitFullscreen) document.exitFullscreen();
          else if (document.webkitExitFullscreen) document.webkitExitFullscreen();
          return;
        }

        // Если НЕ в фуллскрине — входим
        const wrapper = video.closest('.clip-item') || video;
        activeFullscreenVideo = video;
        
        pauseAllVideos(video);
        video.muted = false;
        video.play().catch(()=>{});

        if (wrapper.requestFullscreen) {
          wrapper.requestFullscreen();
        } else if (wrapper.webkitRequestFullscreen) {
          wrapper.webkitRequestFullscreen();
        } else if (video.webkitEnterFullscreen) {
          video.webkitEnterFullscreen();
        }
      });
    }

    // 5. Включаем звук при первом клике (обход автоплея)
    video.addEventListener('play', () => {
      if (!video.dataset.soundOn) {
        video.muted = false;
        video.dataset.soundOn = 'true';
        soundAllowed = true; // Разрешаем звук для всех последующих видео
      }
    });
  });

  // 6. Обработка выхода из фуллскрина
  if (!window._fsListenerAdded) {
    window._fsListenerAdded = true;
    document.addEventListener('fullscreenchange', () => {
      // Если вышли из фуллскрина
      if (!document.fullscreenElement && activeFullscreenVideo) {
        isExitingFullscreen = true; // Включаем блокировку

        const feed = document.getElementById('clipFeed');
        const wrapper = activeFullscreenVideo.closest('.clip-item');

        // 1. Принудительно скроллим ленту к текущему видео (мгновенно)
        if (feed && wrapper) {
          feed.scrollTop = wrapper.offsetTop;
        }

        // 2. Возобновляем именно это видео
        pauseAllVideos(activeFullscreenVideo);
        activeFullscreenVideo.muted = false;
        activeFullscreenVideo.play().catch(()=>{});

        // 3. Возвращаем иконку на место
        document.querySelectorAll('.fullscreen-btn').forEach(btn => btn.textContent = '⛶');

        // 4. Снимаем блокировку через 500 мс (когда браузер закончит ресайз)
        setTimeout(() => {
          isExitingFullscreen = false;
          
          // Синхронизируем observer с текущим положением
          if (clipObserver && feed && wrapper) {
            // Проверим, какое видео сейчас видно
            const itemRect = wrapper.getBoundingClientRect();
            const feedRect = feed.getBoundingClientRect();
            // Если видео всё ещё в зоне видимости, ничего не делаем
          }
        }, 500);
      }
    });
  }
}

async function openComments(clipId) {
  const dlg = document.getElementById('commentsDlg');
  const list = document.getElementById('commentsList');
  list.innerHTML = 'Загрузка...';
  dlg.classList.add('open');

  const load = async () => {
    const res = await fetch(`${API}/api/clips/${clipId}/comments`);
    const comments = await res.json();
    if (!comments.length) {
      list.innerHTML = '<p class="empty">Пока нет комментариев</p>';
      return;
    }
    list.innerHTML = comments.map(c => {
      const author = c.display_name || c.nickname;
      return `
        <div class="comment-row">
          <strong>@${c.nickname}</strong>
          <p>${escapeHtml(c.text)}</p>
        </div>
      `;
    }).join('');
  };
  await load();

  const form = document.getElementById('commentForm');
  form.onsubmit = async (e) => {
    e.preventDefault();
    const token = getToken();
    if (!token) { alert('Войдите, чтобы комментировать'); return; }
    const text = form.text.value.trim();
    if (!text) return;
    await fetch(`${API}/api/clips/${clipId}/comments`, {
      method: 'POST',
      headers: {
        'Authorization': `Bearer ${token}`,
        'Content-Type': 'application/json',
      },
      body: JSON.stringify({ text }),
    });
    form.text.value = '';
    await load();
    
    const btn = document.querySelector(`.comment-btn[data-clip-id="${clipId}"] .comment-count`);
    if (btn) btn.textContent = parseInt(btn.textContent) + 1;
  };
}

document.getElementById('commentsClose').addEventListener('click', () => {
  document.getElementById('commentsDlg').classList.remove('open');
});

document.addEventListener('DOMContentLoaded', loadClips);

// ===== Переход к клипу по ?clip=ID =====
function jumpToClip() {
  const urlClip = new URLSearchParams(location.search).get('clip');
  if (!urlClip) return;

  let attempts = 0;

  const tryScroll = () => {
    const el = document.querySelector(`[data-clip-id="${urlClip}"]`) || document.getElementById(`clip-${urlClip}`);
    if (!el) {
      if (attempts < 30) {
        attempts++;
        setTimeout(tryScroll, 100);
      }
      return;
    }

    // Явный скролл контейнера/страницы
    const feed = document.getElementById('clipFeed');
    if (feed && feed.scrollHeight > feed.clientHeight + 10) {
      feed.scrollTo({ top: el.offsetTop - feed.clientHeight / 2, behavior: 'smooth' });
    } else {
      el.scrollIntoView({ behavior: 'smooth', block: 'center' });
    }

    el.classList.add('clip-highlight');
    setTimeout(() => el.classList.remove('clip-highlight'), 2500);
  };

  tryScroll();
}



