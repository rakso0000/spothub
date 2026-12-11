const API = 'http://localhost:8080';

function getToken() {
  try {
    const me = JSON.parse(localStorage.getItem('me'));
    return me ? me.token : null;
  } catch { return null; }
}

async function loadCurrent() {
  const token = getToken();
  if (!token) { location.href = 'index.html'; return; }
  const res = await fetch(`${API}/api/me`, {
    headers: { 'Authorization': `Bearer ${token}` }
  });
  if (!res.ok) { location.href = 'index.html'; return; }
  const p = await res.json();
  const f = document.getElementById('settingsForm');
  f.display_name.value = p.display_name || '';
  f.bio.value = p.bio || '';
  f.city.value = p.city || '';
  f.skill_level.value = p.skill_level || '';
  if (p.sports) {
    p.sports.forEach(s => {
      const cb = f.querySelector(`input[name="sports"][value="${s}"]`);
      if (cb) cb.checked = true;
    });
  }
}

document.getElementById('settingsForm').addEventListener('submit', async (e) => {
  e.preventDefault();
  const token = getToken();
  const f = e.target;
  const sports = Array.from(f.querySelectorAll('input[name="sports"]:checked')).map(cb => cb.value);
  const body = {
    display_name: f.display_name.value,
    bio: f.bio.value,
    city: f.city.value,
    sports: sports,
    skill_level: f.skill_level.value,
  };
  const status = document.getElementById('saveStatus');
  status.textContent = 'Сохранение...';
  try {
    const res = await fetch(`${API}/api/me`, {
      method: 'PATCH',
      headers: {
        'Authorization': `Bearer ${token}`,
        'Content-Type': 'application/json',
      },
      body: JSON.stringify(body),
    });
    if (!res.ok) throw new Error('не удалось сохранить');
    status.textContent = '✅ Сохранено';
    setTimeout(() => location.href = 'profile.html', 800);
  } catch (err) {
    status.textContent = '❌ ' + err.message;
  }
});

document.addEventListener('DOMContentLoaded', loadCurrent);

// === Аватар ===
async function initAvatar() {
  const preview = document.getElementById('avatarPreview');
  const input = document.getElementById('avatarInput');
  const status = document.getElementById('avatarStatus');
  if (!preview || !input) return;

  // показать текущий аватар
  const token = getToken();
  if (token) {
    try {
      const res = await fetch(`${API}/api/me`, { headers: { 'Authorization': `Bearer ${token}` } });
      const me = await res.json();
      if (me.avatar_url) {
        preview.innerHTML = `<img src="${API}${me.avatar_url}" alt="avatar">`;
      } else if (me.display_name || me.nickname) {
        preview.textContent = (me.display_name || me.nickname).charAt(0).toUpperCase();
      }
    } catch (e) { console.error(e); }
  }

  input.addEventListener('change', async () => {
    const file = input.files[0];
    if (!file) return;
    // превью сразу
    preview.innerHTML = `<img src="${URL.createObjectURL(file)}" alt="avatar">`;
    status.textContent = 'Загрузка...';

    const fd = new FormData();
    fd.append('avatar', file);
    try {
      const res = await fetch(`${API}/api/me/avatar`, {
        method: 'POST',
        headers: { 'Authorization': `Bearer ${getToken()}` },
        body: fd,
      });
      if (!res.ok) {
        const err = await res.json();
        throw new Error(err.error || 'ошибка');
      }
      const data = await res.json();
      preview.innerHTML = `<img src="${API}${data.avatar_url}" alt="avatar">`;
      status.textContent = '✅ Аватар обновлён';
    } catch (e) {
      status.textContent = '❌ ' + e.message;
    }
  });
}

document.addEventListener('DOMContentLoaded', initAvatar);
