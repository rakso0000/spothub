const API = 'http://localhost:8080';

async function loadNews() {
  const list = document.getElementById('newsList');
  try {
    const res = await fetch(`${API}/api/news`);
    if (!res.ok) throw new Error('HTTP ' + res.status);
    const text = await res.text();
    const news = text ? JSON.parse(text) : [];
    if (!news.length) {
      list.innerHTML = '<p class="empty">Пока нет новостей</p>';
      return;
    }
    list.innerHTML = news.map(n => `
      <article class="news-card" data-id="${n.id}">
        <div class="news-date">${new Date(n.created_at).toLocaleDateString('ru', {day:'numeric', month:'long', year:'numeric'})}</div>
        <h2 class="news-title">${escapeHtml(n.title)}</h2>
        <div class="news-body">${escapeHtml(n.body).replace(/\n/g, '<br>')}</div>
        ${n.author_nickname ? `<div class="news-author">— @${n.author_nickname}</div>` : ''}
        <div class="news-admin-actions" style="display:none;gap:8px;margin-top:12px;">
          <button class="sm edit-news-btn" data-id="${n.id}" data-title="${escapeHtml(n.title)}" data-body="${escapeHtml(n.body)}">✏️ Редактировать</button>
          <button class="sm danger delete-news-btn" data-id="${n.id}">🗑 Удалить</button>
        </div>
      </article>
    `).join('');

    // Показываем кнопки только модераторам
    const isMod = document.getElementById('newsAdmin') && document.getElementById('newsAdmin').style.display !== 'none';
    if (isMod) {
      document.querySelectorAll('.news-admin-actions').forEach(el => el.style.display = 'flex');
    }

    // Обработчики удаления
    document.querySelectorAll('.delete-news-btn').forEach(btn => {
      btn.addEventListener('click', async () => {
        if (!confirm('Удалить новость?')) return;
        const token = getToken();
        try {
          const res = await fetch(`${API}/api/news/${btn.dataset.id}`, {
            method: 'DELETE',
            headers: { 'Authorization': `Bearer ${token}` }
          });
          if (!res.ok) throw new Error('HTTP ' + res.status);
          loadNews(); // перезагрузить
        } catch (e) { alert('Ошибка: ' + e.message); }
      });
    });

    // Обработчики редактирования (заполняем форму)
    document.querySelectorAll('.edit-news-btn').forEach(btn => {
      btn.addEventListener('click', () => {
        const form = document.getElementById('newsForm');
        form.title.value = btn.dataset.title;
        form.body.value = btn.dataset.body;
        form.dataset.editId = btn.dataset.id;
        document.querySelector('#newsAdmin h3').textContent = '✏️ Редактировать новость';
        document.querySelector('#newsForm button[type="submit"]').textContent = 'Сохранить';
        window.scrollTo(0, document.body.scrollHeight);
      });
    });
  } catch (e) {
    console.error(e);
    list.innerHTML = '<p class="empty">Ошибка загрузки</p>';
  }
}

function escapeHtml(s) {
  return s.replace(/[&<>"']/g, m => ({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[m]));
}

document.addEventListener('DOMContentLoaded', loadNews);

// === Админка новостей ===
function getToken() {
  try {
    const me = JSON.parse(localStorage.getItem('me'));
    return me ? me.token : null;
  } catch { return null; }
}

async function checkMod() {
  const token = getToken();
  if (!token) return;
  try {
    const res = await fetch(`${API}/api/admin/reports`, {
      headers: { 'Authorization': `Bearer ${token}` }
    });
    if (res.ok) {
      document.getElementById('newsAdmin').style.display = 'block';
    }
  } catch {}
}

document.addEventListener('DOMContentLoaded', () => {
  checkMod();
  const form = document.getElementById('newsForm');
  if (form) {
    form.addEventListener('submit', async (e) => {
      e.preventDefault();
      const status = document.getElementById('newsStatus');
      status.textContent = 'Публикация...';
      try {
        const res = await fetch(`${API}/api/news`, {
          method: 'POST',
          headers: {
            'Authorization': `Bearer ${getToken()}`,
            'Content-Type': 'application/json',
          },
          body: JSON.stringify({
            title: form.title.value,
            body: form.body.value,
          }),
        });
        if (!res.ok) {
          const errText = await res.text();
          let msg = 'HTTP ' + res.status;
          try { msg = JSON.parse(errText).error || msg; } catch {}
          throw new Error(msg);
        }
        status.textContent = '✅ Опубликовано';
        form.reset();
        loadNews();
      } catch (e) {
        status.textContent = '❌ ' + e.message;
      }
    });
  }
});
