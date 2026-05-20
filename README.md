# NDM_test_DevOps


Nginx использует модуль `geo` чтобы понять пришёл запрос от доверенного внутреннего прокси или от внешнего клиента:

- если запрос пришёл **изнутри** заголовок `X-Forwarded-For` добавляет к цепочке ip предыдущего nginx
- если запрос пришёл **снаружи** заголовок `X-Forwarded-For` сбрасывается и остается только входящий ip


## Запуск

```bash
docker compose up --build -d
docker compose ps
```

Должно подняться 4 контейнера `xff-app`, `nginx1`, `nginx2`, `nginx3`.

Точки входа:
- `localhost:8081` — nginx1 (полная цепочка: nginx1 → nginx2 → nginx3 → app)
- `localhost:8082` — nginx2 (nginx2 → nginx3 → app)
- `localhost:8083` — nginx3 (nginx3 → app)

## Протокол тестирования

### Тест 1. Полная цепочка

```bash
curl http://localhost:8081
```

```
=== Request Headers ===
Accept: */*
User-Agent: curl/8.7.1
X-Forwarded-For: 192.168.65.1, 172.18.0.5, 172.18.0.4

=== Remote Addr ===
RemoteAddr: 172.18.0.3:37170
```

В `X-Forwarded-For` ip клиента + ip nginx1 + ip nginx2. nginx3 виден как `RemoteAddr` приложения. Он последний в цепочке и добавляет свой ip в заголовок до передачи, поэтому `RemoteAddr` это уже его адрес.

---

### Тест 2. Цепочка без nginx1

```bash
curl http://localhost:8082
```

```
=== Request Headers ===
Accept: */*
User-Agent: curl/8.7.1
X-Forwarded-For: 192.168.65.1, 172.18.0.4

=== Remote Addr ===
RemoteAddr: 172.18.0.3:43372
```

ip клиента + ip nginx2.

---

### Тест 3. Один nginx

```bash
curl http://localhost:8083
```

```
=== Request Headers ===
Accept: */*
User-Agent: curl/8.7.1
X-Forwarded-For: 192.168.65.1

=== Remote Addr ===
RemoteAddr: 172.18.0.3:40428
```

Только ip клиента.

---

### Тест 4. Попытка подделки через nginx1

```bash
curl -H "X-Forwarded-For: 6.6.6.6" http://localhost:8081
```

```
=== Request Headers ===
Accept: */*
User-Agent: curl/8.7.1
X-Forwarded-For: 192.168.65.1, 172.18.0.5, 172.18.0.4

=== Remote Addr ===
RemoteAddr: 172.18.0.3:38948
```

`6.6.6.6` в заголовке нет. nginx1 получил запрос снаружи, `geo` вернул `0`, заголовок от клиента сброшен.

---

### Тест 5. Попытка подделки через nginx2

```bash
curl -H "X-Forwarded-For: 6.6.6.6" http://localhost:8082
```

```
=== Request Headers ===
Accept: */*
User-Agent: curl/8.7.1
X-Forwarded-For: 192.168.65.1, 172.18.0.4

=== Remote Addr ===
RemoteAddr: 172.18.0.3:46442
```

`6.6.6.6` нет. Запрос пришёл снаружи, заголовок сброшен.

---

### Тест 6. Попытка подделки через nginx3

```bash
curl -H "X-Forwarded-For: 6.6.6.6" http://localhost:8083
```

```
=== Request Headers ===
Accept: */*
User-Agent: curl/8.7.1
X-Forwarded-For: 192.168.65.1

=== Remote Addr ===
RemoteAddr: 172.18.0.3:46458
```

`6.6.6.6` нет. Все три nginx обрабатывают подделку одинаково.

---

## Возможные доработки

Сейчас`geo` доверяет всей подсети `172.18.0.0/16`. Можно захардкодить статические ip для каждого nginx в `docker-compose.yml` и перечислить их в `geo`.

Так же цепочка прохождения конкретная. Насколько я понимаю, все nginx должны иметь один конфиг и иметь возможность проксировать напрямую в app, а распределять логику надо через балансир.

