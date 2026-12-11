#!/usr/bin/env bash
# Демо всех функций SpotHub. Запускать из корня проекта: bash scripts/demo.sh
API=http://localhost:8080
S=$RANDOM

step() { echo; echo "=== $1 ==="; }
db() { docker compose exec -T db psql -U spothub -d spothub -t -A -c "$1"; }
field() { sed "s/.*\"$1\":\"\{0,1\}\([^\",}]*\).*/\1/"; }
pub() { curl -s "$API$1"; echo; }
req() {
  local m=$1 t=$2 p=$3 b=$4
  if [ -n "$b" ]; then
    curl -s -X "$m" "$API$p" -H "Authorization: Bearer $t" -H "Content-Type: application/json" -d "$b"
  else
    curl -s -X "$m" "$API$p" -H "Authorization: Bearer $t"
  fi
  echo
}
register() {
  curl -s -X POST "$API/api/auth/register" -H "Content-Type: application/json" \
    -d "{\"nickname\":\"$1$S\",\"email\":\"$1$S@test.ru\",\"password\":\"12345678\"}"
}
mk() {
  req POST "$TV" /api/spots "{\"title\":\"$1\",\"description\":\"$2\",\"lat\":$3,\"lon\":$4,\"sports\":[$5]}"
}

step "1. Регистрация четырёх райдеров (в ответе JWT-токен)"
R=$(register vasya); echo "$R"
TV=$(echo "$R" | field token); IDV=$(echo "$R" | field id)
R=$(register petya); TP=$(echo "$R" | field token); IDP=$(echo "$R" | field id)
R=$(register kolya); TK=$(echo "$R" | field token)
R=$(register anya);  TA=$(echo "$R" | field token)
db "UPDATE users SET is_moderator=true WHERE id=$IDV;" > /dev/null
echo "vasya — модератор, petya, kolya и anya — обычные пользователи"

step "2. Защита: создать спот без токена"
curl -s -X POST "$API/api/spots" -H "Content-Type: application/json" -d '{}'; echo

step "3. Vasya добавляет три спота"
S1=$(mk "Парк Горького" "Гладкий асфальт, хорошее освещение" 55.7295 37.6015 '"skate","bmx"' | field id)
S2=$(mk "Музеон" "Плитка, рейлы, людно" 55.7340 37.6050 '"scooter","roller"' | field id)
S3=$(mk "Заброшка у реки" "Битый бетон" 55.7158 37.5534 '"skate"' | field id)
echo "id спотов: $S1, $S2, $S3"

step "4. Карта пока пуста: новые споты ждут модерации"
pub "/api/spots?bbox=37.4,55.6,37.8,55.9"

step "5. Модератор видит очередь и одобряет два спота"
req GET "$TV" /api/admin/spots/pending
req POST "$TV" /api/admin/spots/$S1/approve
req POST "$TV" /api/admin/spots/$S2/approve
echo "(третий спот остаётся на проверке)"

step "6. Обычному пользователю админка закрыта"
req GET "$TP" /api/admin/spots/pending

step "7. Карта: споты в видимой области и фильтр по виду спорта"
pub "/api/spots?bbox=37.4,55.6,37.8,55.9"
echo "только ролики:"
pub "/api/spots?bbox=37.4,55.6,37.8,55.9&sport=roller"

step "8. Оценки безопасности (покрытие, освещение, охрана)"
req PUT "$TV" /api/spots/$S1/rating '{"surface":5,"lighting":4,"security":2}'
req PUT "$TP" /api/spots/$S1/rating '{"surface":4,"lighting":5,"security":3}'
req PUT "$TK" /api/spots/$S1/rating '{"surface":5,"lighting":5,"security":1}'
echo "оценка 7 не принимается:"
req PUT "$TK" /api/spots/$S1/rating '{"surface":7,"lighting":5,"security":1}'

step "9. Карточка спота со средними оценками"
pub "/api/spots/$S1"

step "10. «Я здесь»: petya и kolya отмечаются на споте 1"
req POST "$TP" /api/spots/$S1/checkin
req POST "$TK" /api/spots/$S1/checkin
echo "кто катает сейчас:"
pub "/api/spots/$S1/here"

step "11. Kolya отмечается на споте 2, со спота 1 он уходит автоматически"
req POST "$TK" /api/spots/$S2/checkin
echo "спот 1:"; pub "/api/spots/$S1/here"
echo "спот 2:"; pub "/api/spots/$S2/here"
req DELETE "$TK" /api/spots/$S2/checkin
echo "после «Ушёл», спот 2:"; pub "/api/spots/$S2/here"

step "12. История чата"
MID=$(db "INSERT INTO messages (spot_id,user_id,text) VALUES ($S1,$IDP,'Всем привет, кто катает?') RETURNING id;" | head -1)
pub "/api/spots/$S1/messages"

step "13. Жалобы: три разные жалобы автоматически скрывают сообщение"
req POST "$TV" /api/reports "{\"target_type\":\"message\",\"target_id\":$MID,\"reason\":\"спам и оскорбления\"}"
req POST "$TK" /api/reports "{\"target_type\":\"message\",\"target_id\":$MID,\"reason\":\"спам и оскорбления\"}"
req POST "$TA" /api/reports "{\"target_type\":\"message\",\"target_id\":$MID,\"reason\":\"спам и оскорбления\"}"
echo "история после жалоб (сообщение скрыто):"
pub "/api/spots/$S1/messages"

step "14. Очередь жалоб у модератора"
req GET "$TV" /api/admin/reports

step "15. Бан нарушителя: petya больше не может действовать"
req POST "$TV" /api/admin/users/$IDP/ban
req POST "$TP" /api/spots/$S1/checkin
req POST "$TV" /api/admin/users/$IDP/unban
echo "после разбана:"
req POST "$TP" /api/spots/$S1/checkin

step "ГОТОВО. Для показа чата в реальном времени откройте два окна терминала"
echo
echo "Окно 1 (petya):"
echo "  websocat \"ws://localhost:8080/ws/spots/$S1?token=$TP\""
echo
echo "Окно 2 (kolya):"
echo "  websocat \"ws://localhost:8080/ws/spots/$S1?token=$TK\""
echo
echo "Пишите в любом окне (одной строкой, Enter):"
echo '  {"type":"message","text":"Кто катает сегодня?"}'
echo
echo "Токен модератора для отметок и скрытия сообщений:"
echo "  TV=$TV"
echo "  Спот: $S1"
