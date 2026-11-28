const typeNames = {
    rail: 'Перила',
    stairs: 'Ступени',
    bank: 'Подкат',
    flat: 'Флэт',
    shop: 'Магазин запчастей'
};

const beginnerNames = {
    yes: { text: 'Подходит новичкам', class: 'badge-yes' },
    medium: { text: 'Нужен базовый опыт', class: 'badge-medium' },
    no: { text: 'Для опытных', class: 'badge-no' }
};

let places = [
    {
        id: 1,
        category: 'spot',
        title: 'Грани у театра',
        lat: 47.0282,
        lng: 28.8315,
        type: 'stairs',
        beginner: 'medium',
        desc: 'Широкие ступени и отличные грани. Покрытие ровное, но вечером много прохожих.',
        photo: 'https://images.unsplash.com/photo-1520045892732-304bc3ac5d8e?w=500&q=80',
        reviews: [
            { author: 'Макс', text: 'Отличный спот, накат супер!' }
        ],
        chat: [
            { author: 'Дэн', text: 'Кто сегодня будет к 18:00?' },
            { author: 'Макс', text: 'Я подойду к половине седьмого.' }
        ]
    },
    {
        id: 2,
        category: 'spot',
        title: 'Скейт-площадка в парке',
        lat: 47.0185,
        lng: 28.8210,
        type: 'bank',
        beginner: 'yes',
        desc: 'Плавные подкаты и много ровного места. Идеально, чтобы учиться базовым трюкам.',
        photo: 'https://images.unsplash.com/photo-1564982752979-3f7bc974d29a?w=500&q=80',
        reviews: [],
        chat: [
            { author: 'Алина', text: 'Утром вообще никого нет, кайф.' }
        ]
    },
    {
        id: 3,
        category: 'shop',
        title: 'BoardShop & Запчасти',
        lat: 47.0220,
        lng: 28.8390,
        type: 'shop',
        beginner: 'yes',
        desc: 'В наличии: доски, подвески, подшипники, колеса, наждак и ключи. Работаем с 10:00 до 20:00.',
        photo: 'https://images.unsplash.com/photo-1531565637446-32307b194362?w=500&q=80',
        reviews: [
            { author: 'Игорь', text: 'Помогли подобрать запчасти и сразу поставили.' }
        ],
        chat: [
            { author: 'Админ магазина', text: 'Сегодня завезли свежие деки и воск!' }
        ]
    }
];

let myMap = null;
let markersCollection = null;
let spotLayout = null;
let shopLayout = null;
let isAddingMode = false;
let tempCoords = null;

ymaps.ready(init);

function init() {
    myMap = new ymaps.Map('map', {
        center: [47.0245, 28.8322],
        zoom: 13,
        controls: ['zoomControl', 'geolocationControl']
    });

    markersCollection = new ymaps.GeoObjectCollection();
    myMap.geoObjects.add(markersCollection);

    spotLayout = ymaps.templateLayoutFactory.createClass(
        `<div style="background:#ff5722; color:white; width:30px; height:30px; border-radius:50%; display:flex; align-items:center; justify-content:center; border:2px solid white; box-shadow:0 2px 5px rgba(0,0,0,0.4); transform:translate(-15px,-15px); cursor:pointer;">🛹</div>`
    );

    shopLayout = ymaps.templateLayoutFactory.createClass(
        `<div style="background:#7e22ce; color:white; width:30px; height:30px; border-radius:50%; display:flex; align-items:center; justify-content:center; border:2px solid white; box-shadow:0 2px 5px rgba(0,0,0,0.4); transform:translate(-15px,-15px); cursor:pointer;">🔧</div>`
    );

    // Клик по карте при включенном режиме добавления точки
    myMap.events.add('click', function (e) {
        if (!isAddingMode) return;
        const coords = e.get('coords');
        tempCoords = { lat: coords[0], lng: coords[1] };
        isAddingMode = false;
        document.getElementById('addModeBanner').classList.add('hidden');
        document.getElementById('addModal').classList.remove('hidden');
    });

    // Геолокация пользователя
    if (ymaps.geolocation) {
        ymaps.geolocation.get({ provider: 'browser', mapStateAutoApply: false })
            .then(function (res) {
                const userCoords = res.geoObjects.position;
                if (userCoords && userCoords.length === 2) {
                    const userMarker = new ymaps.Placemark(userCoords, {
                        balloonContent: 'Вы находитесь здесь'
                    }, {
                        preset: 'islands#blueCircleDotIcon'
                    });
                    myMap.geoObjects.add(userMarker);
                }
            })
            .catch(function () { });
    }

    renderMarkers();
}

function renderMarkers() {
    if (!markersCollection || !myMap) return;
    markersCollection.removeAll();

    const selectedType = document.getElementById('typeFilter').value;
    const onlyBeginner = document.getElementById('beginnerFilter').checked;

    places.forEach(place => {
        if (selectedType !== 'all' && place.type !== selectedType) return;
        if (onlyBeginner && place.beginner !== 'yes' && place.category !== 'shop') return;

        const isShop = place.category === 'shop';
        const placemark = new ymaps.Placemark(
            [place.lat, place.lng],
            { hintContent: place.title },
            {
                iconLayout: isShop ? shopLayout : spotLayout,
                iconShape: {
                    type: 'Circle',
                    coordinates: [0, 0],
                    radius: 16
                }
            }
        );

        placemark.events.add('click', function () {
            openSpotDetails(place.id);
        });

        markersCollection.add(placemark);
    });
}

function openSpotDetails(id) {
    const place = places.find(p => p.id === id);
    if (!place) return;

    const sidebar = document.getElementById('spotSidebar');
    const content = document.getElementById('spotContent');
    sidebar.classList.remove('hidden');

    const bInfo = beginnerNames[place.beginner];
    const badgesHtml = place.category === 'shop'
        ? `<span class="badge badge-shop">🔧 Магазин запчастей</span>`
        : `<span class="badge badge-type">${typeNames[place.type]}</span>
           <span class="badge ${bInfo.class}">${bInfo.text}</span>`;

    const reviewsHtml = place.reviews.length
        ? place.reviews.map(r => `<div class="review-item"><b>${r.author}:</b> ${r.text}</div>`).join('')
        : '<p style="color:#777; font-size:14px;">Отзывов пока нет. Будьте первым!</p>';

    const chatHtml = place.chat.length
        ? place.chat.map(c => `<div class="chat-msg"><b>${c.author}:</b> ${c.text}</div>`).join('')
        : '<p style="color:#777; font-size:14px;">В чате пока тихо...</p>';

    content.innerHTML = `
        <h2>${place.title}</h2>
        <div style="margin-top:8px;">${badgesHtml}</div>
        <img src="${place.photo}" alt="${place.title}" class="spot-img">
        <p style="font-size:15px; line-height:1.4;">${place.desc}</p>

        <h3 class="section-title">Отзывы райдеров (${place.reviews.length})</h3>
        <div id="reviewsList">${reviewsHtml}</div>
        <form class="review-form" onsubmit="addReview(event, ${place.id})">
            <input type="text" id="reviewInput" placeholder="Оставить отзыв о споте..." required>
            <button type="submit" class="btn-primary">ОК</button>
        </form>

        <h3 class="section-title">💬 Чат этого места</h3>
        <div class="chat-box" id="chatBox">${chatHtml}</div>
        <form class="chat-form" onsubmit="addChatMessage(event, ${place.id})">
            <input type="text" id="chatInput" placeholder="Написать в чат..." required>
            <button type="submit" class="btn-primary">➤</button>
        </form>
    `;
}
function addReview(event, placeId) {
    event.preventDefault();
    const input = document.getElementById('reviewInput');
    const place = places.find(p => p.id === placeId);
    place.reviews.push({ author: 'Райдер (Вы)', text: input.value });
    openSpotDetails(placeId);
}

function addChatMessage(event, placeId) {
    event.preventDefault();
    const input = document.getElementById('chatInput');
    const place = places.find(p => p.id === placeId);
    place.chat.push({ author: 'Вы', text: input.value });
    openSpotDetails(placeId);
}

document.getElementById('addSpotBtn').addEventListener('click', () => {
    isAddingMode = true;
    document.getElementById('addModeBanner').classList.remove('hidden');
    document.getElementById('spotSidebar').classList.add('hidden');
});

document.getElementById('cancelAddBtn').addEventListener('click', () => {
    isAddingMode = false;
    document.getElementById('addModeBanner').classList.add('hidden');
});

document.getElementById('closeModalBtn').addEventListener('click', () => {
    document.getElementById('addModal').classList.add('hidden');
});

document.getElementById('newSpotForm').addEventListener('submit', (e) => {
    e.preventDefault();
    if (!tempCoords) return;

    const photoInput = document.getElementById('spotPhoto');
    let photoUrl = 'https://images.unsplash.com/photo-1547447134-cd3f5c716030?w=500&q=80';

    if (photoInput.files && photoInput.files[0]) {
        photoUrl = URL.createObjectURL(photoInput.files[0]);
    }

    const newPlace = {
        id: Date.now(),
        category: 'spot',
        title: document.getElementById('spotTitle').value,
        lat: tempCoords.lat,
        lng: tempCoords.lng,
        type: document.getElementById('spotType').value,
        beginner: document.getElementById('spotBeginner').value,
        desc: document.getElementById('spotDesc').value,
        photo: photoUrl,
        reviews: [],
        chat: []
    };

    places.push(newPlace);
    renderMarkers();

    document.getElementById('newSpotForm').reset();
    document.getElementById('addModal').classList.add('hidden');
    tempCoords = null;
    openSpotDetails(newPlace.id);
});

document.getElementById('closeSidebar').addEventListener('click', () => {
    document.getElementById('spotSidebar').classList.add('hidden');
});

document.getElementById('typeFilter').addEventListener('change', renderMarkers);
document.getElementById('beginnerFilter').addEventListener('change', renderMarkers);