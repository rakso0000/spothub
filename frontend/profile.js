const API = 'http://localhost:8080';

function getToken() {
  try {
    const me = JSON.parse(localStorage.getItem('me'));
    return me ? me.token : null;
  } catch { return null; }
}

function getNickFromURL() {
  const params = new URLSearchParams(location.search);
  return params.get('nickname');
}

async function loadProfile() {
  const nick = getNickFromURL();
  const token = getToken();
  let url = nick ? `${API}/api/users/${nick}` : `${API}/api/me`;
  const headers = {};
  if (!nick && token) headers['Authorization'] = `Bearer ${token}`;

  try {
    const res = await fetch(url, { headers });
    if (!res.ok) throw new Error('профиль не найден');
    const p = await res.json();
    renderProfile(p, token, nick);
    loadClips(p.nickname);
    loadSpots(p.nickname);
  } catch (e) {
    document.getElementById('displayName').textContent = 'Ошибка: ' + e.message;
  }
}

function renderProfile(p, token, urlNick) {
  document.getElementById('headerNick').textContent = '@' + p.nickname;
  document.getElementById('displayName').textContent = p.display_name || p.nickname;
  document.getElementById('nickname').textContent = '@' + p.nickname;
  const avatarEl = document.getElementById('avatar');
  if (p.avatar_url) {
    avatarEl.innerHTML = `<img src="${API}${p.avatar_url}" alt="avatar" style="width:100%;height:100%;object-fit:cover;border-radius:50%;">`;
  } else {
    avatarEl.textContent = (p.display_name || p.nickname).charAt(0).toUpperCase();
  }

  if (p.bio) document.getElementById('bio').textContent = p.bio;

  const meta = [];
  if (p.city) meta.push('📍 ' + p.city);
  if (p.skill_level) meta.push('🎯 ' + p.skill_level);
  meta.push(`🎬 ${p.clips_count || 0} клипов`);
  meta.push(`🛹 ${p.spots_count || 0} спотов`);
  document.getElementById('meta').textContent = meta.join(' · ');

  if (p.sports && p.sports.length) {
    document.getElementById('sports').innerHTML = p.sports
      .map(s => `<span class="sport-tag">${s}</span>`).join('');
  }

  // Показываем "Редактировать" только для своего профиля (без ?nickname=)
  if (!urlNick && token) {
    document.getElementById('editBtn').style.display = 'inline-block';
  }
}

async function loadClips(nickname) {
  try {
    const res = await fetch(`${API}/api/users/${nickname}/clips`);
    const clips = await res.json();
    const grid = document.getElementById('clipsGrid');
    if (!clips.length) {
      grid.innerHTML = '<p class="empty">Пока нет клипов</p>';
      return;
    }

    // определяем, свой ли профиль
    let myNick = null;
    try { myNick = JSON.parse(localStorage.getItem('me') || 'null')?.nickname; } catch {}
    const isOwner = myNick && myNick === nickname;

    grid.innerHTML = clips.map(c => `
      <div class="clip-thumb" data-clip-id="${c.id}">
        <video src="${API}${c.video_url}" preload="metadata" muted></video>
        <button class="clip-delete-btn" data-id="${c.id}" type="button">Удалить</button>
      </div>
    `).join('');

    // Делегирование: клик по клипу — переход, кнопка удаления — удалить
    grid.querySelectorAll('[data-clip-id]').forEach(el => {
      const id = el.getAttribute('data-clip-id');
      el.addEventListener('click', (e) => {
        if (e.target.closest('.clip-delete-btn')) return;
        location.href = `clips.html?clip=${id}`;
      });
    });
    grid.querySelectorAll('.clip-delete-btn').forEach(btn => {
      btn.addEventListener('click', async (e) => {
        e.stopPropagation();
        const id = btn.getAttribute('data-id');
        if (!confirm('Удалить клип?')) return;
        const token = JSON.parse(localStorage.getItem('me') || 'null')?.token;
        if (!token) return;
        const r = await fetch(`${API}/api/clips/${id}`, {
          method: 'DELETE',
          headers: { Authorization: 'Bearer ' + token }
        });
        if (r.ok) {
          btn.closest('[data-clip-id]')?.remove();
          if (typeof toast === 'function') toast('Клип удалён');
        } else {
          if (typeof toast === 'function') toast('Не удалось удалить');
        }
      });
    });
  } catch (e) {
    console.error(e);
  }
}

async function loadSpots(nickname) {
  try {
    const res = await fetch(`${API}/api/users/${nickname}/spots`);
    const spots = await res.json();
    const list = document.getElementById('spotsList');
    if (!spots.length) {
      list.innerHTML = '<p class="empty">Пока нет спотов</p>';
      return;
    }
    list.innerHTML = spots.map(s => `
      <div class="spot-row">
        <strong>${s.title}</strong>
        <p>${s.description || ''}</p>
      </div>
    `).join('');
  } catch (e) {
    console.error(e);
  }
}

// Табы
document.querySelectorAll('.tab-btn').forEach(btn => {
  btn.addEventListener('click', () => {
    document.querySelectorAll('.tab-btn').forEach(b => b.classList.remove('active'));
    btn.classList.add('active');
    const tab = btn.dataset.tab;
    document.getElementById('tabClips').style.display = tab === 'clips' ? 'block' : 'none';
    document.getElementById('tabSpots').style.display = tab === 'spots' ? 'block' : 'none';
  });
});

document.addEventListener('DOMContentLoaded', loadProfile);

// === Загрузка клипа ===
async function initUpload() {
  const btn = document.getElementById('uploadClipBtn');
  if (!btn) return;
  // показываем кнопку только для своего профиля
  if (!getNickFromURL()) btn.style.display = 'inline-block';

  // загружаем список своих спотов в select
  const token = getToken();
  if (token) {
    try {
      const res = await fetch(`${API}/api/spots/my`, {
        headers: { 'Authorization': `Bearer ${token}` }
      });
      const spots = await res.json();
      const sel = document.getElementById('spotSelect');
      spots.forEach(s => {
        const opt = document.createElement('option');
        opt.value = s.id;
        opt.textContent = s.title;
        sel.appendChild(opt);
      });
    } catch (e) { console.error(e); }
  }

  btn.addEventListener('click', () => {
    document.getElementById('uploadDlg').showModal();
  });

  document.getElementById('uploadForm').addEventListener('submit', async (e) => {
    e.preventDefault();
    const f = e.target;
    const status = document.getElementById('uploadStatus');
    status.textContent = 'Загрузка...';

    const fd = new FormData();
    fd.append('video', f.video.files[0]);
    if (f.title.value) fd.append('title', f.title.value);
    if (f.spot_id.value) fd.append('spot_id', f.spot_id.value);

    try {
      const res = await fetch(`${API}/api/clips/upload`, {
        method: 'POST',
        headers: { 'Authorization': `Bearer ${getToken()}` },
        body: fd,
      });
      if (!res.ok) {
        const err = await res.json();
        throw new Error(err.error || 'ошибка загрузки');
      }
      status.textContent = '✅ Загружено!';
      setTimeout(() => {
        document.getElementById('uploadDlg').close();
        location.reload();
      }, 800);
    } catch (err) {
      status.textContent = '❌ ' + err.message;
    }
  });
}

document.addEventListener('DOMContentLoaded', initUpload);
