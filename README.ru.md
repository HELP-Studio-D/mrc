<div align="center">

# MRC

**Go-фреймворк для серверных приложений поверх бинарного TCP-протокола [MMA](https://github.com/Edestuss0/MMA-Network-protocol).**

[English](README.md) · **Русский**

</div>


MRC предоставляет Go API для создания сервера, регистрации маршрутов и обработчиков, организации middleware-цепочек, работы с запросами и ответами, двусторонних Channel-соединений и базовой авторизации на JWT и bcrypt.

В основе MRC лежат четыре основных объекта: `Engine`, `Context`, `Request` и `AuthManager`. Низкоуровневая обработка TCP-соединений, кадров протокола и сетевого ввода-вывода выполняется движком MMA. MRC преобразует его callbacks в более удобные Go-обработчики.

MRC работает поверх собственного бинарного протокола MMA. MMA не копирует HTTP и не пытается его заменить

## Содержание

- [1. Обзор](#1-обзор)
- [2. Краткое описание всех функций MRC](#2-краткое-описание-всех-функций-MRC)
- [3. Установка и быстрый старт](#3-установка-и-быстрый-старт)
- [4. Конфигурация сервера](#4-конфигурация-сервера)
- [5. Engine и жизненный цикл](#5-engine-и-жизненный-цикл)
- [6. Маршрутизация и группы](#6-маршрутизация-и-группы)
- [7. Request и Context](#7-request-и-context)
- [8. Разбор входных данных](#8-разбор-входных-данных)
- [9. Формирование ответов](#9-формирование-ответов)
- [10. Middleware](#10-middleware)
- [11. Channel](#11-channel)
- [12. Авторизация: JWT, Claims и bcrypt](#12-авторизация-jwt-claims-и-bcrypt)
- [13. Ошибки и статусы](#13-ошибки-и-статусы)
- [14. Ограничения и особенности реализации](#14-ограничения-и-особенности-реализации)
- [15. Проверка](#15-проверка)
- [16. Дополнительные типы и низкоуровневые API](#16-дополнительные-типы-и-низкоуровневые-api)
- [17. Структура репозитория](#17-структура-репозитория)

---

## 1. Обзор

### 1.1. Модель приложения

MRC разделяет серверную логику на несколько уровней:

| Уровень | Ответственность |
|---|---|
| `Engine` | Конфигурация, жизненный цикл сервера, регистрация обработчиков, глобальные middleware и доступ к Auth |
| `RouterGroup` | Префиксы маршрутов и групповые middleware |
| `Context` | Управление цепочкой, хранение request-scoped данных и формирование ответа |
| `Request` | Opcode, версия, ID, маршрут, options, payload и context запроса |
| `ChannelContext` | Доступ к Channel-соединению и отправка сообщений |
| `AuthManager` | Выпуск и проверка JWT, хеширование и проверка паролей |
| `middleware` | Готовые Logger и Recovery |
| MMA C ABI | TCP-соединения, бинарный framing, исполнение callback и отправка ответов |

---

## 2. Краткое описание публичного API MRC

`e` — экземпляр `*mrc.Engine`, полученный при инициализации сервера.

### 2.1. Инициализация и конфигурация

| Функция | Описание |
|---|---|
| `mrc.Default()` | Создаёт Engine со стандартными параметрами MMA, переопределяя адрес прослушивания на 127.0.0.1 и порт на 8080. При ошибке получения конфигурации или создания Engine вызывает panic. |
| `mrc.DefaultConfig()` | Получает стандартную конфигурацию сервера из MMA C ABI и возвращает `mrc.Config`. |
| `mrc.DefaultServerConfig()` | Получает стандартную конфигурацию сервера из MMA C ABI и возвращает `mrc.ServerConfig`. |
| `mrc.New(cfg)` | Создаёт High-level `Engine` на основе переданной конфигурации. При наличии TLS создаёт сервер с TLS. |
| `mrc.NewWithOptions(options...)` | Получает стандартную конфигурацию, применяет переданные функциональные опции по порядку и создаёт `Engine`. |

### 2.2. Функциональные опции

Опции имеют тип `mrc.Option` — функция `func(*mrc.Config) error`. Передаются в `mrc.NewWithOptions()`.

| Функция | Описание |
|---|---|
| `mrc.WithBindIP(ip)` | Устанавливает IP-адрес, на котором сервер будет принимать подключения. |
| `mrc.WithPort(port)` | Устанавливает TCP-порт сервера. |
| `mrc.WithMaxInFlight(limit)` | Устанавливает максимальное количество одновременно обрабатываемых запросов. |
| `mrc.WithMaxBatch(limit)` | Устанавливает максимальный размер пакета ответов перед отправкой. |
| `mrc.WithMaxConnections(limit)` | Устанавливает максимальное количество подключений. |
| `mrc.WithFramer(config)` | Задаёт конфигурацию бинарного формата кадров MMA. |
| `mrc.WithDrainTimeout(duration)` | Устанавливает время ожидания отправки оставшихся данных при закрытии подключения. |
| `mrc.WithShutdownGrace(duration)` | Устанавливает период ожидания активных задач при завершении сервера. |
| `mrc.WithRequestTimeout(duration)` | Устанавливает тайм-аут обработки запроса. |
| `mrc.WithWriteTimeout(duration)` | Устанавливает тайм-аут записи ответа. |
| `mrc.WithSocketBackoff(duration)` | Устанавливает задержку перед повторной попыткой неудачной операции с сокетом. |
| `mrc.WithSystemNotifications(enabled)` | Включает или отключает системные уведомления о запуске и состоянии Engine. |
| `mrc.WithSystemOutput(writer)` | Устанавливает `io.Writer` для системных уведомлений. |
| `mrc.WithTLS(certPath, keyPath)` | Задаёт пути к TLS-сертификату и приватному ключу. |
| `mrc.WithTLSHandshakeTimeout(duration)` | Устанавливает тайм-аут TLS handshake. |

### 2.3. Engine

| Функция | Описание |
|---|---|
| `e.Run(ctx)` | Запускает Low-level сервер и блокирует выполнение до отмены `ctx` или вызова `e.Close()`. При отмене контекста инициирует закрытие сервера. |
| `e.Close()` | Закрывает сервер и освобождает связанные нативные ресурсы. После успешного закрытия повторный вызов не выполняет повторное закрытие. |
| `e.ConfigureAuth(cfg)` | Создаёт и устанавливает `AuthManager` в `e.Auth`. Вызывать до запуска Engine. |
| `e.ChangeConfig(config)` | Передаёт новую конфигурацию работающему серверу. Обновляет `e.ServerConfig` после успешного изменения. |
| `e.BoundPort()` | Возвращает фактический порт, на котором сервер начал принимать подключения. |
| `e.Use(handlers...)` | Добавляет глобальные middleware для маршрутов, регистрируемых после вызова. |
| `e.Handle(route, handlers...)` | Регистрирует обычный обработчик маршрута. К цепочке добавляются глобальные middleware, зарегистрированные до вызова. |
| `e.HandleChannel(route, handler)` | Регистрирует обработчик Channel-маршрута. |
| `e.Group(prefix, handlers...)` | Создаёт группу маршрутов с указанным префиксом и собственными middleware. |
| `e.SendToChannel(connectionID, message)` | Отправляет сообщение в Channel по указанному ID подключения. ID `0` используется для широковещательной отправки. |
| `e.Broadcast(message)` | Отправляет сообщение всем подключённым Channel. |

**Модули Engine:**

| Поле / функция | Описание |
|---|---|
| `e.Low` | Интерфейс прямого доступа к Low-level API MMA. Не предоставляет `Start()` и `Close()`, поскольку жизненным циклом управляет Engine. |
| `e.Auth` | Экземпляр `AuthManager`. Устанавливается через `e.ConfigureAuth()`. |
| `e.Middleware.Logger()` | Возвращает стандартный Logger middleware. Самостоятельно его не регистрирует. |
| `e.Middleware.Recovery()` | Возвращает стандартный Recovery middleware. Самостоятельно его не регистрирует. |

### 2.4. Context

`c` — экземпляр `*mrc.Context`, передаваемый в обычный обработчик `mrc.HandlerFunc`.

**Управление цепочкой обработчиков**

| Функция | Описание |
|---|---|
| `c.Next()` | Запускает оставшуюся часть цепочки middleware и обработчиков. |
| `c.Abort()` | Прерывает выполнение оставшейся части цепочки. |
| `c.IsAborted()` | Возвращает состояние прерывания цепочки. |

**Контекст запроса и хранилище данных**

| Функция | Описание |
|---|---|
| `c.Context()` | Возвращает стандартный `context.Context` текущего запроса. |
| `c.Active()` | Проверяет, доступен ли Context для дальнейшей работы. |
| `c.Set(key, value)` | Сохраняет значение в request-scoped хранилище. |
| `c.Get(key)` | Получает значение из хранилища и возвращает признак его наличия. |
| `c.GetString(key)` | Получает значение типа `string`. |
| `c.GetInt(key)` | Получает значение типа `int`. |
| `c.GetBool(key)` | Получает значение типа `bool`. |
| `c.GetFloat32(key)` | Получает значение типа `float32`. |
| `c.GetFloat64(key)` | Получает значение типа `float64`. |
| `c.MustGet(key)` | Получает значение или вызывает panic, если ключ отсутствует. |
| `c.Delete(key)` | Удаляет значение из request-scoped хранилища. |

Типизированные getters выполняют проверку конкретного Go-типа. Они не преобразуют значения между числовыми типами; при отсутствии значения или несовпадении типа возвращают нулевое значение.

**Ошибки и состояние ответа**

| Функция | Описание |
|---|---|
| `c.Error(err)` | Сохраняет ошибку приложения в текущем Context. |
| `c.Errors()` | Возвращает список сохранённых ошибок приложения. |
| `c.Err()` | Возвращает первую ошибку, возникшую при записи ответа. Не возвращает список ошибок из `c.Error()`. |
| `c.Written()` | Проверяет, был ли сформирован payload ответа. |
| `c.ResponseStatus()` | Возвращает установленный статус ответа. |
| `c.ResponseSize()` | Возвращает размер сформированного payload в байтах. |

**Чтение и разбор запроса**

| Функция | Описание |
|---|---|
| `c.ShouldBindJSON(destination)` | Декодирует JSON из `c.Request.Payload` в переданную структуру. При ошибке возвращает её без автоматической отправки ответа. |
| `c.BindJSON(destination)` | Декодирует JSON. При ошибке сохраняет её через `c.Error()`, прерывает цепочку и отправляет ответ со статусом `StatusBadRequest`. |

**Формирование ответа**

| Функция | Описание |
|---|---|
| `c.Status(status)` | Устанавливает статус ответа без записи payload. |
| `c.JSON(status, value)` | Сериализует значение в JSON и записывает его в payload с `content-type: application/json`. |
| `c.Bytes(status, contentType, bytes)` | Записывает переданный байтовый payload с указанным Content-Type. |
| `c.String(status, format, values...)` | Формирует строку через `fmt.Sprintf` и записывает её с `text/plain; charset=utf-8`. |
| `c.AddResponseOption(key, value)` | Добавляет метаданные в ответ MMA. |
| `c.AbortWithStatusJSON(status, value)` | Формирует JSON-ответ и прерывает цепочку обработчиков. |
| `c.AbortWithStatus(status)` | Устанавливает статус без payload и прерывает цепочку обработчиков. |

**Работа с аутентификацией**

| Функция | Описание |
|---|---|
| `c.SetToken(token)` | Сохраняет `*mrc.Token` в Context. |
| `c.Token()` | Получает сохранённый `*mrc.Token` и признак его наличия. |
| `c.MustToken()` | Получает сохранённый токен или вызывает panic. |
| `c.ClearToken()` | Удаляет сохранённый токен. |
| `c.SetClaims(claims)` | Сохраняет `*mrc.Claims` в Context. При передаче `nil` удаляет Claims. |
| `c.Claims()` | Получает Claims и признак наличия. |
| `c.MustClaims()` | Получает Claims или вызывает panic с `claims.ErrClaimsNotFound`. |
| `c.ClearClaims()` | Удаляет сохранённые Claims. |

`c.Expire()` — инвалидирует Context после завершения callback: сбрасывает ссылки на Request, response writer, handlers и request-scoped данные. Используется внутренними адаптерами MRC.

### 2.5. Request

`c.Request` — объект `*mrc.Request`, содержащий данные входящего MMA-запроса.

| Функция | Описание |
|---|---|
| `r.Context()` | Возвращает `context.Context`, связанный с выполнением запроса. |
| `r.GetOption(key)` | Ищет опцию по ключу и возвращает её строковое значение и признак наличия. |
| `r.GetOptionBytes(key)` | Получает значение опции в виде `[]byte`. |

Поля `Request`: `Opcode`, `Version`, `ReqID`, `Route`, `Options`, `Payload`.

### 2.6. ChannelContext

`c` — экземпляр `*mrc.ChannelContext`, передаваемый в Channel-обработчик.

| Функция | Описание |
|---|---|
| `c.Context()` | Возвращает контекст текущего Channel callback. |
| `c.SendBytes(payload)` | Отправляет байтовый payload в текущее Channel-подключение. |
| `c.SendMessage(message)` | Отправляет `ChannelMessage` в текущее Channel-подключение. |
| `c.Broadcast(message)` | Отправляет `ChannelMessage` всем Channel-подключениям. |
| `c.Err()` | Возвращает сохранённую ошибку отправки. |
| `c.Expire()` | Инвалидирует ChannelContext после завершения callback и освобождает ссылки на отправителя и Request. |

`SendBytes()` и `SendMessage()` не возвращают ошибку отправки. В текущей реализации ошибка, возвращённая отправителем при этих вызовах, игнорируется. Внутренний путь `Broadcast()` сохраняет ошибку в `writeErr`, доступную через `Err()`.

### 2.7. Аутентификация — `mrc/auth`

| Функция | Описание |
|---|---|
| `auth.NewAuthManager(cfg)` | Создаёт AuthManager. Проверяет конфигурацию JWT и bcrypt. |
| `auth.NewClaims(subject)` | Создаёт Claims с указанным Subject и инициализированным хранилищем Data. |
| `auth.ExtractBearerToken(authorization)` | Извлекает JWT из строки Authorization с Bearer-схемой. |
| `a.GenerateToken(claims)` | Создаёт и подписывает JWT с алгоритмом HS256 на основе переданных Claims. |
| `a.ParseToken(token)` | Проверяет подпись, срок действия и настроенные ограничения JWT; возвращает Claims. |
| `a.HashPass(password)` | Создаёт bcrypt-хеш пароля. |
| `a.CheckPass(password, hash)` | Проверяет пароль по bcrypt-хешу. Несовпадение пароля возвращает `false, nil`. |
| `a.Middleware(extract)` | Создаёт JWT middleware с пользовательской функцией извлечения токена. При успешной проверке сохраняет Claims в Context; при ошибке прерывает цепочку и отправляет `StatusUnauthorized`. |

`mrc.NewAuthManager()`, `mrc.NewClaims()` и `mrc.ExtractBearerToken()` также доступны в корневом пакете как обёртки над функциями `auth`.

### 2.8. Claims — `mrc/auth/claims`

| Функция | Описание |
|---|---|
| `claims.NewClaims(subject)` | Создаёт Claims с указанным Subject. |
| `c.HasRole(role)` | Проверяет наличие роли. |
| `c.HasAnyRole(roles...)` | Проверяет наличие хотя бы одной из переданных ролей. |
| `c.HasAllRoles(roles...)` | Проверяет наличие всех переданных ролей. |
| `c.AddRole(role)` | Добавляет роль, если она ещё не присутствует. |
| `c.RemoveRole(role)` | Удаляет указанную роль. |
| `c.HasPermission(permission)` | Проверяет наличие разрешения. |
| `c.HasAnyPermission(permissions...)` | Проверяет наличие хотя бы одного из переданных разрешений. |
| `c.HasAllPermissions(permissions...)` | Проверяет наличие всех переданных разрешений. |
| `c.AddPermission(permission)` | Добавляет разрешение, если оно ещё не присутствует. |
| `c.RemovePermission(permission)` | Удаляет указанное разрешение. |
| `c.Set(key, value)` | Записывает пользовательское значение в `Claims.Data`. |
| `c.Value(key)` | Получает пользовательское значение и признак наличия. |
| `c.GetString(key)` | Получает пользовательское значение типа `string`. |
| `c.GetInt(key)` | Получает пользовательское значение типа `int`. |
| `c.GetBool(key)` | Получает пользовательское значение типа `bool`. |
| `c.GetFloat32(key)` | Получает пользовательское значение типа `float32`. |
| `c.GetFloat64(key)` | Получает пользовательское значение типа `float64`. |

Typed getters используют прямое приведение типа, без автоматической конвертации.

### 2.9. Middleware — `mrc/middleware`

| Функция | Описание |
|---|---|
| `middleware.Logger()` | Создаёт Logger middleware с конфигурацией по умолчанию. |
| `middleware.LoggerWithFormatter(formatter)` | Создаёт Logger middleware с пользовательским форматтером логов. |
| `middleware.LoggerWithWriter(writer, routes...)` | Создаёт Logger middleware с пользовательским `io.Writer` и списком исключённых маршрутов. |
| `middleware.LoggerWithConfig(config)` | Создаёт Logger middleware с полной конфигурацией `LogConf`: Formatter, Output, SkipRoutes и Skip. |
| `middleware.DisableConsoleColor()` | Отключает ANSI-цвета для Logger. |
| `middleware.ForceConsoleColor()` | Принудительно включает ANSI-цвета для Logger. |
| `middleware.Recovery()` | Создаёт Recovery middleware с обработчиком по умолчанию и стандартным логированием. |
| `middleware.CustomRecovery(handler)` | Создаёт Recovery middleware с пользовательским обработчиком panic. |
| `middleware.RecoveryWithWriter(writer)` | Создаёт Recovery middleware с указанным `io.Writer` для логирования. |
| `middleware.CustomRecoveryWithWriter(writer, handler)` | Создаёт Recovery middleware с пользовательским writer и обработчиком panic. |

Методы `LogFormatterParams`:

| Функция | Описание |
|---|---|
| `p.StatusCodeColor()` | Возвращает ANSI-цвет, соответствующий статусу ответа. |
| `p.LatencyColor()` | Возвращает ANSI-цвет, соответствующий времени обработки запроса. |
| `p.ResetColor()` | Возвращает ANSI-код сброса цветов терминала. |
| `p.IsOutputColor()` | Проверяет, должен ли форматтер использовать ANSI-цвета. |

Пакет также экспортирует `DefaultWriter` и `DefaultErrorWriter` — стандартные назначения вывода Logger и Recovery.

### 2.10. Low-level API — `mrc/low`

Low-level API предоставляет прямой доступ к MMA C ABI без High-level `Context`, маршрутизатора и автоматической сборки middleware.

**Создание сервера**

| Функция | Описание |
|---|---|
| `low.New(config)` | Создаёт Low-level сервер без TLS на основе `cabi.ServerConfig`. |
| `low.NewWithTLS(config, tlsConfig)` | Создаёт Low-level сервер с TLS на основе конфигурации MMA и TLS. |

**Методы `*low.Server`**

| Функция | Описание |
|---|---|
| `s.Start()` | Запускает нативный MMA-сервер. |
| `s.Close()` | Закрывает нативный сервер и освобождает его ресурсы. |
| `s.ChangeConfig(config)` | Передаёт новую конфигурацию работающему серверу. |
| `s.BoundPort()` | Возвращает порт, на котором сервер фактически принимает подключения. |
| `s.Handle(route, handler)` | Регистрирует низкоуровневый обработчик обычного запроса. |
| `s.HandleChannel(route, handler)` | Регистрирует синхронный Channel-обработчик. |
| `s.HandleChannelAsync(route, handler)` | Регистрирует асинхронный Channel-обработчик. |
| `s.OnChannelConnect(handler)` | Регистрирует обработчик события подключения Channel. |
| `s.OnChannelDisconnect(handler)` | Регистрирует обработчик события отключения Channel. |
| `s.OnChannelConnectAsync(handler)` | Регистрирует асинхронный обработчик подключения Channel. |
| `s.OnChannelDisconnectAsync(handler)` | Регистрирует асинхронный обработчик отключения Channel. |
| `s.SendToChannel(connectionID, response)` | Отправляет низкоуровневый MMA Response в указанное Channel-подключение. |

`e.Low` предоставляет интерфейс `low.API`: `ChangeConfig`, `BoundPort`, `Handle`, `HandleChannel`, `HandleChannelAsync`, `OnChannelConnect`, `OnChannelDisconnect`, `OnChannelConnectAsync`, `OnChannelDisconnectAsync` и `SendToChannel`. Методы `Start()` и `Close()` через `e.Low` недоступны.

### 2.11. Router — `mrc/router`

Пакет доступен для непосредственной работы с маршрутизацией поверх `*low.Server`.

| Функция | Описание |
|---|---|
| `router.New(server, requestTimeout)` | Создаёт Router, связанный с переданным Low-level сервером. |
| `r.Use(handlers...)` | Добавляет глобальные middleware для последующих регистраций маршрутов. Возвращает ошибку при некорректной конфигурации. |
| `r.Handle(route, handlers...)` | Регистрирует обычный маршрут с текущей цепочкой глобальных middleware. |
| `r.HandleChannel(route, handler)` | Регистрирует Channel-маршрут. |
| `r.Group(prefix, handlers...)` | Создаёт группу маршрутов с указанным префиксом и middleware. |

**Методы `*router.RouterGroup`**

| Функция | Описание |
|---|---|
| `g.Handle(route, handlers...)` | Регистрирует маршрут внутри группы с учётом префикса и middleware группы. При ошибке регистрации вызывает panic. |
| `g.Use(handlers...)` | Добавляет middleware в группу и будущие дочерние группы. При некорректных аргументах вызывает panic. |
| `g.Group(prefix, handlers...)` | Создаёт вложенную группу, наследующую текущий префикс и middleware родительской группы. |

### 2.12. Дополнительные публичные функции корневого пакета

| Функция | Описание |
|---|---|
| `mrc.NewContext(request, response, handlers)` | Создаёт Context вручную. Используется для пользовательских интеграций и тестов. |
| `mrc.NewRequest(source, ctx)` | Преобразует низкоуровневый MMA Request в MRC Request. Копирует Options и Payload. |
| `mrc.NewClaims(subject)` | Создаёт Claims для пользователя. |
| `mrc.NewAuthManager(config)` | Создаёт независимый AuthManager. |

### 2.13. Публичные типы и алиасы

| Тип | Назначение |
|---|---|
| `mrc.Engine` | High-level сервер и точка сборки модулей MRC. |
| `mrc.Config` | Общая конфигурация Engine, включающая Server, TLS и системные уведомления. |
| `mrc.ServerConfig` | Конфигурация MMA-сервера. |
| `mrc.FramerConfig` | Конфигурация бинарного формата кадров. |
| `mrc.BigBytesConfig` | Настройки расположения полей длины и ReqID в кадре. |
| `mrc.TLSConfig` | Пути к сертификату и ключу, тайм-аут TLS handshake. |
| `mrc.Option` | Функциональная опция изменения `Config`. |
| `mrc.Status` | Алиас `cabi.ResponseOpcode`. |
| `mrc.HandlerFunc` | Тип High-level обработчика `func(*Context)`. |
| `mrc.HandlersChain` | Срез `[]HandlerFunc`. |
| `mrc.H` | Алиас `map[string]any` для JSON-ответов. |
| `mrc.Context` | Контекст выполнения High-level обработчика. |
| `mrc.Request` | Представление входящего MMA-запроса. |
| `mrc.RequestOption` | Алиас `cabi.Option`. |
| `mrc.ChannelContext` | Контекст Channel callback. |
| `mrc.ChannelMessage` | Структура исходящего Channel-сообщения: ReqID, Payload и Options. |
| `mrc.ChannelHandlerFunc` | Тип Channel-обработчика `func(*ChannelContext)`. |
| `mrc.Claims` | Алиас `auth/claims.Claims`. |
| `mrc.AuthManager` | Менеджер JWT и bcrypt. |
| `mrc.AuthConfig` | Конфигурация AuthManager. |
| `mrc.JWTConfig` | Параметры подписи и проверки JWT. |
| `mrc.PasswordConfig` | Параметры bcrypt. |
| `mrc.RouterGroup` | Группа маршрутов. |
| `mrc.Token` | Структура токена, содержащая Token, ExpiresAt, IssuedAt и Claims. |
| `mrc.ResponseWriter` | Интерфейс записи статуса, payload и опций ответа. |
| `mrc.RouteHandler` | Низкоуровневый callback MMA RouteHandler. |

`mrc.StatusOK`, `mrc.StatusBadRequest`, `mrc.StatusUnauthorized`, `mrc.StatusForbidden`, `mrc.StatusNotFound`, `mrc.StatusConflict`, `mrc.StatusInternalError`, `mrc.StatusMessage`, `mrc.StatusShutdown`, `mrc.StatusChannelConnected` и `mrc.StatusTimeout` — экспортируемые константы статусов MMA.

---

## 3. Установка и быстрый старт

### 3.1. Требования

- Go `1.26.0` или новее — версия, указанная в `go.mod`.
- Go modules.
- Нативная библиотека MMA C ABI для целевой платформы. Она подключается зависимостью `github.com/Edestuss0/MMA-Network-protocol/cabi`.

Установка:

```bash
go get github.com/HELP-Studio-D/mrc
```

### 3.2. Быстрый старт

`NewWithOptions()` создаёт Engine с конфигурацией MMA по умолчанию и применяет функциональные опции. Зарегистрируйте маршруты и middleware до вызова `Run(ctx)`. High-level `Run` сам запускает сервер и закрывает его при отмене контекста; `Close()` также можно вызвать явно.

```go
package main

import (
	"context"
	"errors"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/HELP-Studio-D/mrc"
)

func main() {
	engine, err := mrc.NewWithOptions(
		mrc.WithBindIP("127.0.0.1"),
		mrc.WithPort(8080),
	)
	if err != nil {
		log.Fatal(err)
	}
	defer engine.Close()

	if err := engine.Middleware.Logger(); err != nil {
		log.Fatal(err)
	}

	if err := engine.Handle("hello", func(c *mrc.Context) {
		_ = c.String(mrc.StatusOK, "World!")
	}); err != nil {
		log.Fatal(err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := engine.Run(ctx); err != nil && !errors.Is(err, context.Canceled) {
		log.Fatal(err)
	}
}
```

В примере `hello` — имя MMA route, а не HTTP URL. Для отправки запроса клиент должен сформировать кадр MMA с соответствующим route и opcode `Once`.

### 3.3. Что делает быстрый старт

1. `NewWithOptions()` получает настройки по умолчанию из C ABI и применяет `WithBindIP` и `WithPort`.
2. `Use()` добавляет глобальные middleware.
3. `Handle()` регистрирует маршрут и копирует в него текущую middleware-цепочку.
4. `Run(ctx)` запускает нативный сервер и ожидает отмены контекста или вызова `Close()`.

---

## 4. Конфигурация сервера

### 4.1. `ServerConfig`

Конфигурация может быть получена через `DefaultConfig()` и изменена вручную, либо сформирована через `NewWithOptions()`.

```go
config, err := mrc.DefaultConfig()
if err != nil {
	log.Fatal(err)
}

config.BindIP = "127.0.0.1"
config.Port = 9000
config.MaxInFlight = 2048
config.RequestTimeout = 5 * time.Second

engine, err := mrc.New(config)
if err != nil {
	log.Fatal(err)
}
```

Поля `ServerConfig`:

| Поле | Тип | Назначение |
|---|---|---|
| `BindIP` | `string` | IP-адрес привязки listener |
| `Port` | `uint16` | TCP-порт |
| `MaxBatch` | `uint32` | Максимальное число ответов в batch перед flush |
| `MaxInFlight` | `uint32` | Глобальный лимит одновременно обрабатываемых запросов |
| `Framer` | `FramerConfig` | Раскладка бинарного кадра и лимит тела сообщения |
| `MaxConnections` | `uint32` | Лимит соединений |
| `DrainTimeout` | `time.Duration` | Время на отправку накопленных ответов при закрытии соединения |
| `ShutdownGrace` | `time.Duration` | Период ожидания выполняющихся задач при остановке сервера |
| `RequestTimeout` | `time.Duration` | Таймаут обработки запроса в нативной конфигурации и deadline Go request context |

`DefaultConfig()` получает значения по умолчанию от C ABI MMA. Для текущей конфигурации по умолчанию используются:

| Параметр | Значение по умолчанию |
|---|---:|
| `BindIP` | `0.0.0.0` |
| `Port` | `8080` |
| `MaxBatch` | `16` |
| `MaxInFlight` | `1024` |
| `MaxConnections` | `128000` |
| `DrainTimeout` | `2s` |
| `ShutdownGrace` | `10s` |
| `RequestTimeout` | `10s` |
| `Framer.HeaderLength` | `29` |
| `Framer.MaxMessageLength` | `10000000` байт |

### 4.2. Функциональные опции

`Option` — функция `func(*ServerConfig) error`. Опции передаются в `NewWithOptions()` и применяются последовательно. При повторном указании одного параметра побеждает последняя опция.

```go
engine, err := mrc.NewWithOptions(
	mrc.WithBindIP("0.0.0.0"),
	mrc.WithPort(9000),
	mrc.WithMaxBatch(64),
	mrc.WithMaxInFlight(2048),
	mrc.WithMaxConnections(10000),
	mrc.WithDrainTimeout(2*time.Second),
	mrc.WithShutdownGrace(10*time.Second),
	mrc.WithRequestTimeout(3*time.Second),
)
if err != nil {
	log.Fatal(err)
}
```

| Опция | Изменяемое поле | Проверка в Go-опции |
|---|---|---|
| `WithBindIP(ip)` | `BindIP` | Пустая строка отклоняется |
| `WithPort(port)` | `Port` | Дополнительной проверки нет; конфигурацию проверяет C ABI |
| `WithMaxBatch(limit)` | `MaxBatch` | Ноль отклоняется |
| `WithMaxInFlight(limit)` | `MaxInFlight` | Ноль отклоняется |
| `WithMaxConnections(limit)` | `MaxConnections` | Ноль отклоняется |
| `WithFramer(config)` | `Framer` | Копирует все поля; проверка выполняется нативной конфигурацией |
| `WithDrainTimeout(duration)` | `DrainTimeout` | Значение передаётся без дополнительной проверки опцией |
| `WithShutdownGrace(duration)` | `ShutdownGrace` | Значение передаётся без дополнительной проверки опцией |
| `WithRequestTimeout(duration)` | `RequestTimeout` | Значение передаётся без дополнительной проверки опцией |

`NewWithOptions()` сначала вызывает `DefaultConfig()`, поэтому опции изменяют значения по умолчанию, а не создают конфигурацию с нулевыми полями.

### 4.3. `FramerConfig`

`FramerConfig` определяет wire-раскладку протокола MMA. Конфигурации клиента и сервера должны совпадать.

```go
type FramerConfig struct {
	MaxMessageLength uint32
	OpcodePos        uint8
	VersionPos       uint8
	RouteLenPos      uint8
	RouteOrder       uint8
	PayloadOrder     uint8
	OptionsOrder     uint8
	OptionsCountPos  uint8
	OptionsKeyFirst  bool
	HeaderLength     uint8
	BigBytesConfig   BigBytesConfig
}

type BigBytesConfig struct {
	OptionsLenOrder uint8
	PayloadLenOrder uint8
	ReqIDOrder      uint8
}
```

| Поле | Назначение |
|---|---|
| `HeaderLength` | Размер заголовка; в стандартной раскладке — 29 байт |
| `MaxMessageLength` | Максимальный размер секций тела кадра |
| `OpcodePos` | Позиция opcode в заголовке, нумерация с 1 |
| `VersionPos` | Позиция версии протокола, нумерация с 1 |
| `RouteLenPos` | Позиция длины route, нумерация с 1 |
| `OptionsCountPos` | Позиция количества options, нумерация с 1 |
| `RouteOrder` | Порядок секции route в теле кадра |
| `OptionsOrder` | Порядок секции options в теле кадра |
| `PayloadOrder` | Порядок секции payload в теле кадра |
| `OptionsKeyFirst` | Порядок key/value внутри option |
| `BigBytesConfig.OptionsLenOrder` | Позиция 4-байтового поля длины options |
| `BigBytesConfig.PayloadLenOrder` | Позиция 4-байтового поля длины payload |
| `BigBytesConfig.ReqIDOrder` | Позиция 4-байтового поля request ID |

Для изменения одного поля удобно сначала получить конфигурацию по умолчанию:

```go
config, err := mrc.DefaultConfig()
if err != nil {
	log.Fatal(err)
}

config.Framer.HeaderLength = 32
config.Framer.MaxMessageLength = 2_000_000

engine, err := mrc.New(config)
if err != nil {
	log.Fatal(err)
}
```

Все wire-параметры, кроме серверного лимита `MaxMessageLength`, должны соответствовать конфигурации клиента. Изменение раскладки только на одной стороне нарушает разбор кадров.

### 4.4. Изменение конфигурации во время работы

`Engine.ChangeConfig(newConfig)` передаёт новую конфигурацию запущенному C ABI серверу. Вызов разрешён после запуска Engine.

```go
next, err := mrc.DefaultConfig()
if err != nil {
	log.Fatal(err)
}

next.RequestTimeout = 5 * time.Second
if err := engine.ChangeConfig(next); err != nil {
	log.Fatal(err)
}
```

Изменение конфигурации делегируется MMA C ABI. Не все параметры применяются к уже работающему серверу: адрес listener, `MaxBatch`, `MaxConnections`, `MaxInFlight` и `ShutdownGrace` не являются полностью динамическими настройками в текущем C ABI. Wire-параметры должны синхронно обновляться и на клиентской стороне.

Go request context MRC получает timeout из конфигурации при создании `Engine`; `ChangeConfig()` обновляет конфигурацию нативного сервера и экспортированную `Engine.ServerConfig`, но не обновляет сохранённое внутреннее значение Go timeout.

---

## 5. Engine и жизненный цикл

`Engine` — точка сборки модулей MRC. Он предоставляет `Low`, `Auth` и `Middleware`, а также управляет конфигурацией и жизненным циклом High API. Реализации маршрутизации, низкоуровневого сервера, авторизации и middleware находятся в отдельных пакетах.

### 5.1. API Engine

| Метод / поле | Назначение |
|---|---|
| `New(Config)` / `NewWithOptions(...)` | Создать High-level Engine |
| `Handle(route, handlers...) error` | Зарегистрировать обычный маршрут |
| `HandleChannel(route, handler) error` | Зарегистрировать High-level channel handler |
| `Group(prefix, handlers...)` | Создать группу маршрутов |
| `Run(ctx) error` | Запустить сервер и ждать отмены контекста или `Close()` |
| `Close() error` | Остановить MMA и освободить ресурсы |
| `ChangeConfig(ServerConfig) error` | Изменить настройки, поддерживаемые работающим сервером |
| `SendToChannel(...)` / `Broadcast(...)` | Отправить сообщение в канал |
| `ConfigureAuth(AuthConfig) error` | Настроить модуль Auth Engine |

У Engine есть три точки доступа к модулям:

- `engine.Low` — низкоуровневые операции MMA. Интерфейс намеренно не содержит `Start()` и `Close()`: когда Low подключён к High, жизненным циклом управляет Engine.
- `engine.Auth` — JWT, middleware аутентификации и операции с паролями. Сначала вызовите `engine.ConfigureAuth(...)`.
- `engine.Middleware` — регистрация глобальных middleware и готовые Logger / Recovery.

Пакет `mrc/low` можно использовать напрямую, когда приложение хочет самостоятельно управлять низкоуровневым сервером.

### 5.2. Жизненный цикл

```text
New / NewWithOptions
        |
        v
Регистрация middleware и маршрутов
        |
        v
      Run(ctx)
        |
        +---- запускает Low server
        +---- ждёт отмены ctx или Engine.Close()
                    |
                    v
                 Low.Close()
                    |
                    +---- останавливает MMA и освобождает native resources
                    |
                    v
                 Run() возвращается
```

`Run(ctx)` сам запускает сервер. Не нужно создавать отдельную горутину, которая ждёт системный сигнал и вызывает `Close()`: используйте `signal.NotifyContext` в `main` и передавайте контекст в `Run`. Если другая горутина вызывает `Engine.Close()`, `Run()` разблокируется после успешного закрытия нативного сервера.

После успешного закрытия `Close()` можно вызывать повторно — он вернёт `nil`. Одновременные вызовы ждут один и тот же процесс закрытия и получают его результат. Если нативное закрытие завершилось ошибкой, Engine остаётся доступен для повторной попытки.

### 5.3. Получение bound port

```go
port, err := engine.BoundPort()
if err != nil {
	log.Fatal(err)
}
log.Printf("MMA server listens on port %d", port)
```

Порт доступен после успешного запуска нативного сервера. Если сервер не инициализирован или ещё не выполнил bind, метод возвращает ошибку.

---

## 6. Маршрутизация и группы

### 6.1. Обычные маршруты

Обработчик имеет тип:

```go
type HandlerFunc func(*Context)
```

Регистрация:

```go
engine.Handle("users.get", func(c *mrc.Context) {
	_ = c.JSON(mrc.StatusOK, mrc.H{
		"id":   "user-42",
		"name": "Alex",
	})
})
```

Маршрут — имя команды MMA. В текущем API нет отдельных методов `GET`, `POST`, `PUT`, `PATCH` или `DELETE`; нет URL-параметров, wildcard-маршрутов и автоматического разделения по HTTP method.

Маршруты регистрируются до запуска сервера. Route должен быть непустой UTF-8 строкой и укладываться в протокольный лимит 255 байт. Имена чувствительны к регистру.

`Engine.Handle()` возвращает ошибку проверки route, конфликта с уже зарегистрированным route или отказа нативной регистрации.

### 6.2. Группы

`RouterGroup` объединяет маршруты под общим префиксом и добавляет локальные middleware.

```go
api := engine.Group("api")

api.Handle("health", func(c *mrc.Context) {
	_ = c.JSON(mrc.StatusOK, mrc.H{"status": "ok"})
})

v1 := api.Group("v1")
v1.Handle("users", listUsers)
v1.Handle("profile", getProfile)
```

Вложенные группы наследуют middleware родительской группы, зарегистрированные на момент создания дочерней группы:

```go
api := engine.Group("api", apiAccessMiddleware)

v1 := api.Group("v1", versionMiddleware)
v1.Handle("users", listUsers)
```

Префикс группы и route объединяются через точку: `api` + `users.list` превращается в `api.users.list`. Пустые сегменты и лишние точки удаляются; слеши не являются разделителями route.

### 6.3. Middleware и порядок выполнения

Глобальные middleware регистрируются через `Engine.Use()`, групповые — через `RouterGroup.Use()` или аргументы `Group()`, маршрутные обработчики передаются в `Handle()`.

Порядок цепочки:

1. Глобальные middleware Engine.
2. Middleware родительской группы.
3. Middleware дочерних групп по уровню вложенности.
4. Обработчики маршрута в порядке передачи в `Handle()`.

```go
engine.Use(requestLogMiddleware)

api := engine.Group("api", apiMiddleware)
v1 := api.Group("v1", versionMiddleware)

v1.Handle("users", authMiddleware, listUsers)
```

Цепочка собирается при регистрации маршрута. Глобальные middleware, добавленные через `engine.Use()` до регистрации route, попадут в него, даже если группа была создана раньше. Middleware, добавленное после регистрации route, не попадёт в уже зарегистрированную цепочку. `Group()` копирует middleware родителя при создании дочерней группы, а `RouterGroup.Use()` влияет на маршруты, зарегистрированные после вызова. Регистрация выполняется до запуска Engine.

`Engine.Handle()` и `RouterGroup.Handle()` возвращают ошибку регистрации.

### 6.4. Семантика `Next()` и `Abort()`

`Context.Next()` запускает оставшуюся часть цепочки. Основной цикл `Next()` также продолжает переходить к следующим обработчикам после возврата текущего обработчика. Поэтому простое завершение middleware не останавливает цепочку.

```go
func requestTiming(c *mrc.Context) {
	started := time.Now()

	c.Next()

	log.Printf("route=%q elapsed=%s", c.Request.Route, time.Since(started))
}
```

`Abort()` устанавливает флаг остановки; оставшиеся обработчики не запускаются:

```go
func requireOption(c *mrc.Context) {
	if _, exists := c.Request.GetOption("client-id"); !exists {
		c.Abort()
		_ = c.JSON(mrc.StatusBadRequest, mrc.H{"error": "client-id is required"})
	}
}
```

`IsAborted()` возвращает состояние флага.

---

## 7 Request и Context

### 7.1. Request

`Context.Request` содержит объект `*Request`.

```go
type Request struct {
	Opcode  cabi.RequestOpcode
	Version uint8
	ReqID   uint32
	Route   string
	Options []RequestOption
	Payload []byte
}
```

| Поле | Назначение |
|---|---|
| `Opcode` | Тип запроса MMA: `ChannelConnect`, `Once` или `ChannelMessage` |
| `Version` | Версия протокола |
| `ReqID` | Идентификатор запроса, возвращаемый в ответе |
| `Route` | Имя зарегистрированного маршрута |
| `Options` | Метаданные кадра; `RequestOption` — alias типа `cabi.Option` |
| `Payload` | Тело запроса в байтах |

Доступ к options:

```go
authorization, exists := c.Request.GetOption("authorization")
if !exists {
	// Option отсутствует.
}

raw, exists := c.Request.GetOptionBytes("authorization")
```

`GetOption()` возвращает строку, `GetOptionBytes()` — байты. Сравнение ключей выполняется посимвольно и чувствительно к регистру. `Options` протокола MMA — это метаданные бинарного кадра, а не HTTP-заголовки.

`Request.Context()` возвращает стандартный `context.Context`. Если Request или его внутренний контекст отсутствует, возвращается `context.Background()`.

### 7.2. Context

`Context` передаётся каждому `HandlerFunc`. Он предоставляет Request, работу с middleware-цепочкой, request-scoped storage, ошибки и методы ответа. Конструктор `NewContext(request, response, handlers)` также экспортирован для низкоуровневой интеграции; стандартный маршрут создаёт Context автоматически.

| Метод | Назначение |
|---|---|
| `Next()` | Выполняет оставшуюся часть цепочки |
| `Abort()` | Прерывает оставшуюся часть цепочки |
| `IsAborted()` | Возвращает признак прерывания |
| `Context()` | Возвращает `Request.Context()` |
| `Set(key, value)` | Сохраняет значение в хранилище текущего запроса |
| `Get(key)` | Возвращает значение и признак наличия |
| `MustGet(key)` | Возвращает значение или вызывает panic при отсутствии ключа |
| `Delete(key)` | Удаляет значение из request-scoped storage |
| `Error(err)` | Добавляет ошибку в список ошибок запроса |
| `Errors()` | Возвращает копию списка ошибок запроса |
| `Written()` | Показывает, записан ли payload ответа |
| `ResponseStatus()` | Возвращает текущий статус ответа |
| `ResponseSize()` | Возвращает размер записанного payload в байтах |

Пример request-scoped storage:

```go
func loadUser(c *mrc.Context) {
	c.Set("user-id", "user-42")
}

func profile(c *mrc.Context) {
	userID, exists := c.Get("user-id")
	if !exists {
		_ = c.JSON(mrc.StatusInternalError, mrc.H{"error": "user context missing"})
		return
	}

	_ = c.JSON(mrc.StatusOK, mrc.H{"user_id": userID})
}
```

Хранилище существует только в пределах текущего `Context`. Оно не является хранилищем сессий между запросами.

### 7.3. Ошибки запроса

`Error()` добавляет ошибку в список `Context.Errors()`. Сам по себе вызов `Error()` не меняет response status, не записывает payload и не прерывает цепочку.

```go
if err := doWork(c.Context()); err != nil {
	c.Error(err)
	_ = c.JSON(mrc.StatusInternalError, mrc.H{"error": "operation failed"})
	return
}
```

`Errors()` возвращает копию среза, чтобы вызывающий код не мог изменить внутренний список через полученный срез. Ошибки используются, в частности, Logger middleware.

### 7.4. Срок жизни Context

`Context` и `ChannelContext` относятся к одному callback. После его завершения MRC вызывает внутренний `expire()`: Context становится неактивным, response writer и handlers освобождаются, request-scoped map очищается.

Context не предназначен для хранения после возврата обработчика. Не передавайте его в фоновые горутины и не используйте после завершения callback. Для фоновой работы копируются необходимые значения, а жизненным циклом задачи управляет отдельный `context.Context`.

---

## 8. Разбор входных данных

### 8.1. `ShouldBindJSON`

`ShouldBindJSON(destination)` декодирует `Request.Payload` в переданную структуру с помощью стандартного `encoding/json`.

```go
type CreateUserRequest struct {
	Name string `json:"name"`
	Age  int    `json:"age"`
}

func createUser(c *mrc.Context) {
	var input CreateUserRequest

	if err := c.ShouldBindJSON(&input); err != nil {
		_ = c.JSON(mrc.StatusBadRequest, mrc.H{"error": "invalid JSON payload"})
		return
	}

	_ = c.JSON(mrc.StatusOK, mrc.H{
		"name": input.Name,
		"age":  input.Age,
	})
}
```

Метод возвращает `ErrEmptyPayload`, если payload пустой. Валидация обязательных полей и проверка бизнес-правил не выполняются.

### 8.2. `BindJSON`

`BindJSON(destination)` использует `ShouldBindJSON()`. При ошибке он:

1. Добавляет исходную ошибку в `Context.Errors()`.
2. Формирует JSON-ответ со статусом `StatusBadRequest` и телом `{"error":"Invalid JSON payload"}`.
3. Прерывает дальнейшее выполнение цепочки через `Abort()`.
4. Возвращает исходную ошибку; если запись ответа тоже завершилась ошибкой, возвращается объединённая ошибка через `errors.Join()`.

```go
func createUser(c *mrc.Context) {
	var input CreateUserRequest
	if err := c.BindJSON(&input); err != nil {
		return
	}

	_ = c.JSON(mrc.StatusOK, mrc.H{"created": true})
}
```

Разбор JSON запроса выполняется `encoding/json`; сериализация JSON-ответа выполняется отдельной библиотекой `go-json`.

---

## 9. Формирование ответов

### 9.1. JSON

`JSON(status, value)` сериализует значение через `github.com/goccy/go-json` и записывает полученные байты в payload. Response builder может удерживать payload до завершения MMA callback.

```go
if err := c.JSON(mrc.StatusOK, mrc.H{
	"id":   "user-42",
	"name": "Alex",
}); err != nil {
	c.Error(err)
}
```

`mrc.H` — alias `map[string]any`.

Для сериализации используется `json.Marshal`. Payload не возвращается в пул буферов, поскольку MMA response builder может удерживать его до завершения route callback.

### 9.2. String

`String(status, format, values...)` формирует строку через `fmt.Sprintf` и задаёт content type `text/plain; charset=utf-8`.

```go
_ = c.String(mrc.StatusOK, "hello, %s", "MMA")
```

### 9.3. Data

`Data(status, contentType, data)` записывает произвольный byte payload. Если `contentType` непустой, он добавляется как response option `content-type`.

```go
_ = c.Data(
	mrc.StatusOK,
	"application/octet-stream",
	[]byte{0x01, 0x02, 0x03},
)
```

### 9.4. Status

`Status(status)` устанавливает статус без записи payload:

```go
if err := c.Status(mrc.StatusNotFound); err != nil {
	c.Error(err)
}
```

`Status()` не устанавливает `Written() == true`. После него payload может быть записан отдельно через `JSON`, `String` или `Data`; эти методы передают собственный аргумент status в операцию записи.

### 9.5. Response options

`AddResponseOption(key, value)` добавляет метаданные в ответ. В стандартной реализации используются следующие правила:

- ключ и значение не должны быть пустыми;
- ключи сравниваются с учётом регистра;
- повторное добавление того же ключа с тем же значением возвращает `nil`;
- повторное добавление того же ключа с другим значением возвращает ошибку;
- после записи payload ответ считается завершённым, и последующие операции записи не разрешаются.

```go
_ = c.AddResponseOption("cache-control", "no-store")
_ = c.JSON(mrc.StatusOK, mrc.H{"status": "ok"})
```

Константы:

| Константа | Значение |
|---|---|
| `OptionContentType` | `content-type` |
| `MIMEApplicationJSON` | `application/json` |
| `MIMETextPlain` | `text/plain; charset=utf-8` |

`JSON()` автоматически добавляет `application/json`; `String()` — `text/plain; charset=utf-8`; `Data()` использует переданный тип содержимого.

### 9.6. Прерывание цепочки с ответом

```go
_ = c.AbortWithStatus(mrc.StatusForbidden)
```

Или с JSON payload:

```go
_ = c.AbortWithStatusJSON(
	mrc.StatusBadRequest,
	mrc.H{"error": "invalid request"},
)
```

Оба метода вызывают `Abort()`. Первый устанавливает status без payload, второй сериализует JSON и записывает payload.

### 9.7. Однократная запись

После успешной записи payload `Context.Written()` возвращает `true`. Последующие записи payload через `JSON`, `String` или `Data` отклоняются с `ErrResponseAlreadySent`. `Status()` и `AddResponseOption()` также проверяют, доступна ли запись.

Ошибки операций записи возвращаются вызывающему методу. Некоторые ошибки дополнительно сохраняются во внутреннем `writeErr` и возвращаются из нативного route callback после выполнения цепочки. В текущей реализации неуспешная проверка доступности записи в `JSON()` сохраняется в `writeErr`; `String()` и `Data()` возвращают `ErrResponseAlreadySent` напрямую через общую функцию `write()`. Ошибки `Status()` и `AddResponseOption()` также сохраняются. Ошибка сериализации JSON возвращается с префиксом `mrc: JSON encode` и не записывается в `writeErr`. `Context.Error()` — отдельный список ошибок приложения и логирования; он не заменяет `writeErr`.

---

## 10. Middleware

### 10.1. Собственные middleware

Middleware имеет тот же тип, что и обработчик:

```go
type HandlerFunc func(*Context)
```

Регистрация глобального middleware:

```go
engine.Use(requestLog, authentication)
```

Middleware также передаются в `Group()` и `Handle()`.

### 10.2. Logger

Пакет `github.com/HELP-Studio-D/mrc/middleware` содержит готовое middleware логирования.

```go
engine.Use(middleware.Logger())
```

Функции:

| Функция | Назначение |
|---|---|
| `Logger()` | Logger с настройками по умолчанию |
| `LoggerWithFormatter(formatter)` | Logger с пользовательским форматтером |
| `LoggerWithWriter(writer, notLogged...)` | Logger с заданным `io.Writer` и исключениями по именам route |
| `LoggerWithConfig(config)` | Logger с полной конфигурацией |
| `DisableConsoleColor()` | Отключает ANSI-цвета |
| `ForceConsoleColor()` | Принудительно включает ANSI-цвета |

Конфигурация `LogConf`:

| Поле | Тип | Назначение |
|---|---|---|
| `Formatter` | `LogFormatter` | Функция форматирования строки лога |
| `Output` | `io.Writer` | Приёмник вывода; по умолчанию `DefaultWriter` |
| `SkipRoutes` | `[]string` | Имена route, которые не логируются |
| `Skip` | `Skipper` | Функция, возвращающая `true`, если запрос нужно пропустить |

`DefaultWriter` по умолчанию равен `os.Stdout`. Встроенный форматтер включает timestamp, статус, latency, opcode, request ID, route, размер request/response payload, количество options и ошибки из `Context.Errors()`.

`LogFormatterParams` передаёт форматтеру:

- `Request *mrc.Request`;
- `TimeStamp time.Time`;
- `StatusCode int`;
- `Latency time.Duration`;
- `RequestSize`, `ResponseSize`, `OptionsCount`;
- `ErrorMessage string`.

Методы `LogFormatterParams`: `StatusCodeColor()`, `LatencyColor()`, `ResetColor()` и `IsOutputColor()`. Автоматическое определение терминала выполняется для `*os.File`; для других writer цвет по умолчанию не включается.

Пример пользовательского форматтера:

```go
formatter := func(p middleware.LogFormatterParams) string {
	return fmt.Sprintf(
		"route=%s status=%d latency=%s request=%dB response=%dB",
		p.Request.Route,
		p.StatusCode,
		p.Latency,
		p.RequestSize,
		p.ResponseSize,
	)
}

engine.Use(middleware.LoggerWithFormatter(formatter))
```

### 10.3. Recovery

Recovery middleware перехватывает Go panic, возникший во время выполнения оставшейся части request middleware/handler chain.

```go
engine.Use(middleware.Recovery())
```

Доступные функции:

| Функция | Назначение |
|---|---|
| `Recovery()` | Recovery с обработчиком по умолчанию и выводом в `stderr` |
| `CustomRecovery(handler)` | Recovery с пользовательским обработчиком |
| `RecoveryWithWriter(writer)` | Recovery с заданным writer |
| `CustomRecoveryWithWriter(writer, handler)` | Recovery с writer и пользовательским обработчиком |

Тип пользовательского обработчика:

```go
type RecoveryFunc func(c *mrc.Context, recovered any)
```

Recovery сохраняет panic в `Context.Errors()`, собирает stack trace, вызывает `Abort()` и запускает recovery handler. Если обработчик не записал payload, устанавливается `StatusInternalError`. Если сам recovery handler вызывает panic, он также перехватывается внутри Recovery и добавляется в список ошибок.

```go
func handlePanic(c *mrc.Context, recovered any) {
	if c.Written() {
		return
	}

	_ = c.JSON(mrc.StatusInternalError, mrc.H{
		"error": "internal server error",
	})
}

func configureRecovery(engine *mrc.Engine) {
	engine.Use(middleware.CustomRecovery(handlePanic))
}
```

`DefaultErrorWriter` по умолчанию равен `os.Stderr`. При передаче `nil` в `CustomRecoveryWithWriter` stack trace не выводится этим middleware.

---

## 11. Channel

MMA поддерживает два режима соединения: `Once` и `Channel`. `Once` обслуживает отдельные запросы с ответами. `Channel` переводит TCP-соединение в постоянный режим обмена сообщениями.

### 11.1. Регистрация Channel handler

```go
engine.HandleChannel("chat.message", func(c *mrc.ChannelContext) {
	log.Printf("connection=%d route=%q payload=%q",
		c.ConnectionID,
		c.Request.Route,
		c.Request.Payload,
	)

	if err := c.Send([]byte("message received")); err != nil {
		log.Printf("channel send: %v", err)
	}
})
```

`HandleChannel()` возвращает ошибку и проверяет:

- Engine существует и нативный сервер инициализирован;
- Engine не закрыт и ещё не запущен;
- route непустой, handler не `nil`;
- route не зарегистрирован как обычный или Channel route.

Go router проверяет обе таблицы маршрутов, поэтому одно имя нельзя зарегистрировать одновременно как обычный и Channel route.

### 11.2. ChannelContext

| Поле / метод | Назначение |
|---|---|
| `Request` | Запрос, пришедший в Channel handler |
| `ConnectionID` | Идентификатор текущего Channel-соединения |
| `Context()` | Стандартный контекст текущего callback |
| `Send(payload)` | Отправляет payload в текущее соединение |
| `SendMessage(message)` | Отправляет сообщение с `ReqID` и options |
| `Broadcast(payload)` | Отправляет payload всем Channel-соединениям |

`ChannelContext` действителен только во время callback. После его завершения методы отправки возвращают `ErrChannelContextExpired`.

### 11.3. Отправка из Engine

`Engine.SendToChannel(connectionID, message)` отправляет сообщение конкретному соединению. Идентификатор `0` зарезервирован для широковещательной отправки.

```go
message := mrc.ChannelMessage{
	ReqID:   100,
	Payload: []byte("server notification"),
	Options: []mrc.RequestOption{
		{Key: "event", Value: "notification"},
	},
}

if err := engine.SendToChannel(connectionID, message); err != nil {
	log.Printf("send to channel: %v", err)
}

if err := engine.Broadcast(message); err != nil {
	log.Printf("broadcast: %v", err)
}
```

`ChannelMessage` содержит `ReqID`, `Payload` и `Options`. Исходящий opcode для этих сообщений устанавливается MRC как `StatusMessage`.

### 11.4. Протокольная семантика

- Клиент переводит соединение в Channel mode через opcode `ChannelConnect`.
- После подключения клиент отправляет сообщения с opcode `ChannelMessage` и route зарегистрированного Channel handler.
- Успешная обработка `ChannelMessage` не создаёт обычный request/response-ответ.
- `SendToChannel(0, ...)` и `Broadcast()` отправляют сообщение всем channel-подписчикам.
- Успешный вызов отправки означает принятие сообщения нативной очередью, а не подтверждение доставки клиенту.
- В реализации MMA используется ограниченная broadcast-очередь. Медленный получатель может пропустить сообщения при переполнении очереди.
- Channel push и обычные ответы используют общий исходящий поток соединения; строгий взаимный порядок между ними не гарантируется.

`ChannelContext.Context()` создаётся через `context.WithCancel()` и отменяется после callback. `RequestTimeout` не задаёт deadline этому Go-контексту Channel handler.

---

## 12. Авторизация: JWT, Claims и bcrypt

Auth находится в отдельном пакете `github.com/HELP-Studio-D/mrc/auth` и доступен через `engine.Auth` после вызова `engine.ConfigureAuth()`.

### 12.1. Конфигурация Auth

```go
err := engine.ConfigureAuth(mrc.AuthConfig{
	JWT: mrc.JWTConfig{
		SigningKey: []byte(os.Getenv("MRC_JWT_SECRET")),
		Issuer:     "example-api",
		Audience:   []string{"example-clients"},
		AccessTTL:  15 * time.Minute,
		Leeway:     5 * time.Second,
	},
	Password: mrc.PasswordConfig{
		BcryptCost: 12,
	},
})
if err != nil {
	log.Fatal(err)
}
```

| Тип / поле | Назначение и проверка |
|---|---|
| `AuthConfig.JWT` | Параметры подписи и проверки JWT |
| `AuthConfig.Password` | Настройки хеширования паролей |
| `JWTConfig.SigningKey` | HMAC-ключ HS256; минимум 32 байта |
| `JWTConfig.Issuer` | Ожидаемый issuer; проверяется, если задан |
| `JWTConfig.Audience` | Ожидаемая audience; проверяется, если список не пуст |
| `JWTConfig.AccessTTL` | Срок действия access token; должен быть больше нуля |
| `JWTConfig.Leeway` | Допустимое расхождение часов; не может быть отрицательным |
| `PasswordConfig.BcryptCost` | Стоимость bcrypt; `0` означает `bcrypt.DefaultCost` |

`NewAuthManager(cfg)` создаёт самостоятельный `*AuthManager`. `ConfigureAuth()` выполняет ту же инициализацию и сохраняет менеджер в `engine.Auth`. Конфигурация может быть установлена до запуска Engine. Повторный вызов до запуска заменяет текущий AuthManager.

### 12.2. Claims

`Claims` — данные пользователя, сериализуемые в JWT.

```go
claims := mrc.NewClaims("user-42")
claims.AddRole("admin")
claims.AddPermission("users:read")
claims.AddPermission("users:write")
claims.Set("tenant_id", "tenant-7")

jwtString, err := engine.Auth.GenerateToken(claims)
if err != nil {
	log.Fatal(err)
}
```

Структура:

| Поле | JSON claim | Назначение |
|---|---|---|
| `Subject` | `sub` | Идентификатор пользователя |
| `Roles` | `roles` | Роли |
| `Permissions` | `permissions` | Разрешения |
| `Data` | `data` | Дополнительные пользовательские значения |

Методы `Claims`:

| Метод | Назначение |
|---|---|
| `NewClaims(subject)` | Создаёт claims с subject и инициализированной Data map |
| `AddRole(role)` / `RemoveRole(role)` | Добавляет или удаляет роль; повторная роль не добавляется |
| `HasRole(role)` | Проверяет наличие роли |
| `HasAnyRole(roles...)` | Проверяет наличие хотя бы одной из ролей |
| `HasAllRoles(roles...)` | Проверяет наличие всех ролей |
| `AddPermission(permission)` / `RemovePermission(permission)` | Добавляет или удаляет permission; дубликаты не добавляются |
| `HasPermission(permission)` | Проверяет permission |
| `HasAnyPermission(permissions...)` | Проверяет хотя бы один permission |
| `HasAllPermissions(permissions...)` | Проверяет все permissions |
| `Set(key, value)` | Сохраняет дополнительный claim в `Data` |
| `Value(key)` | Получает дополнительный claim |

`GenerateToken()` автоматически добавляет `iss`, `sub`, `aud` (если настроена), `iat` и `exp`. Срок действия вычисляется из `AccessTTL`.

### 12.3. Генерация и проверка JWT

```go
claims := mrc.NewClaims(user.ID)
claims.AddRole("user")

accessToken, err := engine.Auth.GenerateToken(claims)
if err != nil {
	return err
}

verifiedClaims, err := engine.Auth.ParseToken(accessToken)
if err != nil {
	return err
}

log.Println("authenticated subject:", verifiedClaims.Subject)
```

`ParseToken()`:

- принимает только HS256;
- проверяет подпись HMAC;
- требует наличие `exp` и проверяет срок действия;
- проверяет `iat`, если он присутствует;
- проверяет `iss`, если `Issuer` задан;
- проверяет `aud`, если `Audience` задан;
- требует непустой `sub`.

Истёкший токен возвращает ошибку, совместимую с `ErrTokenExpired`; остальные ошибки разбора и проверки возвращают `ErrInvalidToken`. Токен подписывается, но не шифруется: содержимое JWT доступно для чтения его обладателю.

В модуле Auth реализованы access-токены. Refresh token, серверное хранилище сессий и отзыв уже выданных токенов не реализованы.

### 12.4. Password hashing

```go
passwordHash, err := engine.Auth.HashPass("correct horse battery staple")
if err != nil {
	log.Fatal(err)
}

valid, err := engine.Auth.CheckPass(
	"correct horse battery staple",
	passwordHash,
)
if err != nil {
	log.Fatal(err)
}
if !valid {
	log.Println("password mismatch")
}
```

`HashPass()` генерирует bcrypt hash со случайной солью и настроенной стоимостью. `CheckPass()` возвращает:

- `(true, nil)` — пароль совпадает;
- `(false, nil)` — пароль не совпадает;
- `(false, error)` — некорректный hash или другая ошибка проверки.

Пустой пароль отклоняется. Длина пароля ограничена 72 байтами — это ограничение bcrypt. Проверяется именно длина в байтах.

### 12.5. JWT middleware

MMA передаёт метаданные через `Request.Options`, поэтому извлечение токена настраивается функцией `TokenExtractor`.

```go
extractToken := func(c *mrc.Context) (string, error) {
	authorization, exists := c.Request.GetOption("authorization")
	if !exists {
		return "", mrc.ErrTokenMissing
	}

	return mrc.ExtractBearerToken(authorization)
}

authMiddleware, err := engine.Auth.Middleware(extractToken)
if err != nil {
	log.Fatal(err)
}

engine.Use(authMiddleware)
```

`ExtractBearerToken()` разбирает строку формата `Bearer <token>`; схема `Bearer` сравнивается без учёта регистра. Извлечение option и его ключа остаётся ответственностью `TokenExtractor`.

При успешной проверке middleware сохраняет `*Claims` в текущем Context через `SetClaims()`. При ошибке извлечения или проверки токена middleware:

- прерывает цепочку;
- отправляет `StatusUnauthorized`;
- записывает JSON `{"error":"unauthorized"}`.

Данные claims доступны обработчикам:

```go
func profile(c *mrc.Context) {
	claims, exists := c.Claims()
	if !exists {
		_ = c.JSON(mrc.StatusUnauthorized, mrc.H{"error": "unauthorized"})
		return
	}

	if !claims.HasPermission("profile:read") {
		_ = c.JSON(mrc.StatusForbidden, mrc.H{"error": "forbidden"})
		return
	}

	_ = c.JSON(mrc.StatusOK, mrc.H{
		"user_id": claims.Subject,
		"roles":   claims.Roles,
	})
}
```

### 12.6. Claims и Token в Context

`Context` предоставляет методы для хранения проверенных claims:

| Метод | Назначение |
|---|---|
| `SetClaims(*Claims)` | Сохраняет claims текущего запроса |
| `Claims() (*Claims, bool)` | Получает claims |
| `MustClaims() *Claims` | Получает claims или вызывает panic `ErrClaimsNotFound` |
| `ClearClaims()` | Удаляет claims из текущего Context |

Отдельно существует структура `mrc.Token`:

```go
type Token struct {
	Token     string
	ExpiresAt time.Time
	IssuedAt  time.Time
	Claims    map[string]string
}
```

Методы `SetToken(*Token)`, `Token() (*Token, bool)`, `MustToken() any` и `ClearToken()` работают с request-scoped storage. Это ручное хранилище значения Token; JWT middleware автоматически помещает в Context именно `Claims`, а не `Token`.

---

## 13. Ошибки и статусы

### 13.1. Статусы ответа

`mrc.Status` — alias `cabi.ResponseOpcode`. Это коды ответа MMA, а не HTTP status codes.

| Константа | Код | Значение |
|---|---:|---|
| `StatusOK` | 1 | Успех |
| `StatusBadRequest` | 2 | Некорректный запрос |
| `StatusUnauthorized` | 3 | Не авторизован |
| `StatusForbidden` | 4 | Доступ запрещён |
| `StatusNotFound` | 5 | Маршрут не найден |
| `StatusConflict` | 6 | Конфликт |
| `StatusInternalError` | 7 | Внутренняя ошибка |
| `StatusMessage` | 8 | Channel-сообщение |
| `StatusShutdown` | 9 | Shutdown opcode |
| `StatusChannelConnected` | 10 | Channel-соединение установлено |
| `StatusTimeout` | 11 | Таймаут |

### 12.2. Ошибки MRC

| Ошибка | Условие |
|---|---|
| `ErrServerNotInitialized` | Engine или нативный сервер не инициализирован |
| `ErrInvalidRoute` | Пустой route или некорректный handler при регистрации Channel route |
| `ErrRouteAlreadyExists` | Route уже зарегистрирован; для `HandleChannel()` проверяется конфликт обычного и Channel route |
| `ErrServerStarted` | Попытка зарегистрировать route или изменить Auth после запуска |
| `ErrContextExpired` | Использование истёкшего Context при операциях, проверяющих его жизненный цикл |
| `ErrResponseAlreadySent` | Повторная запись после успешного payload |
| `ErrResponseUnavailable` | Response writer отсутствует |
| `ErrEmptyPayload` | Пустой payload при JSON binding |
| `ErrChannelContextExpired` | Использование ChannelContext после callback |
| `ErrChannelUnavailable` | Channel sender/handle недоступен |
| `ErrClaimsNotFound` | `MustClaims()` вызван без claims |
| `ErrAuthNotConfigured` | AuthManager не настроен |
| `ErrInvalidAuthConfig` | Неверная AuthConfig |
| `ErrInvalidClaims` | Claims не содержат корректный subject |
| `ErrInvalidToken` | JWT не прошёл проверку |
| `ErrTokenExpired` | JWT истёк |
| `ErrTokenMissing` | Токен отсутствует |
| `ErrEmptyPassword` | Пустой пароль |
| `ErrPasswordTooLong` | Пароль превышает 72 байта |
| `ErrEngineClosed` | Auth configuration вызывается для закрытого Engine |
| `ErrInvalidAuthorizationHeader` | Строка не соответствует схеме Bearer |

`Handle()` и `RouterGroup.Handle()` возвращают ошибки регистрации. `HandleChannel()` также возвращает ошибку регистрации.

### 13.3. Ошибки в Context

`Context.Error(err)` сохраняет ошибку приложения, а `Context.Errors()` возвращает список этих ошибок. Это не то же самое, что ошибка записи ответа: ошибки writer сохраняются отдельно и могут быть возвращены из callback в C ABI.

---

## 14. Ограничения и особенности реализации

- MRC не является HTTP-сервером и не реализует HTTP request methods, URL path parameters, wildcard routing, cookies, HTTP header parsing или `net/http` handler compatibility.
- Route — строковый идентификатор MMA. Его длина ограничена 255 байтами и route должен быть UTF-8.
- `Engine.Handle()`, `RouterGroup.Handle()` и `HandleChannel()` возвращают ошибки регистрации. Один route нельзя одновременно использовать для обычного и Channel handler; конфликт проверяется в Go-слое до обращения к MMA.
- Маршруты и middleware регистрируются до запуска сервера. Цепочка обработчиков копируется при `Handle()`.
- High API предоставляет блокирующий `Run(ctx)` и `Close()`. Отдельного публичного `Stop()` нет. Для самостоятельного Low API доступны `Start()` и `Close()`.
- Закрытый Engine не поддерживает повторный запуск; создайте новый Engine.
- `ChangeConfig()` делегирует обновление C ABI. Не все поля конфигурации динамически применяются к работающему серверу; Go-side request timeout также не обновляется этим методом.
- Request callback получает `context.WithTimeout()` с `ServerConfig.RequestTimeout`. Контекст сообщает об истечении deadline, но не может принудительно завершить произвольный Go-код. Долгие операции должны использовать `c.Context()` или `c.Request.Context()` и поддерживать отмену.
- Синхронные Go callbacks не становятся отменяемыми только из-за `RequestTimeout`. Блокирующий вызов, который не проверяет контекст, продолжает выполняться до своего возврата.
- `ChannelContext.Context()` создаётся с `context.WithCancel()`; отдельный deadline из `RequestTimeout` в него не устанавливается.
- `Context` и `ChannelContext` имеют ограниченный срок жизни. Нельзя хранить их после callback или обращаться к ним из фоновых горутин. Операции с request-scoped map используют mutex, но весь объект Context не является общей потокобезопасной структурой: цепочка обработчиков, состояние ответа и список ошибок не рассчитаны на конкурентное изменение.
- `Context.Errors()` содержит только ошибки, добавленные через `Context.Error()`. Ошибки записи ответа имеют отдельную внутреннюю обработку.
- `Claims.Data` сериализуется в JSON. После разбора JWT динамические числовые значения в `map[string]any` декодируются JSON-декодером в числовые типы по его стандартным правилам (обычно `float64`).
- JWT подписывается HS256, но не шифруется. В Claims не следует помещать секреты и пароли.
- В Auth реализованы access JWT и bcrypt. Refresh tokens, отзыв токенов, OAuth/OIDC и серверное session storage отсутствуют.
- bcrypt ограничивает пароль 72 байтами. В качестве password hash в БД сохраняется строка, возвращённая `HashPass()`.
- SQL-подключения, Query Builder, ORM, миграции, Redis/cache, автоматическая валидация структур и DB repository API в этом исходном коде не реализованы.

---

## 15. Проверка и бенчмарки

### 15.1. Тесты

Из корня модуля:

```bash
go test ./...
go test -v ./...
go test -race ./...
go vet ./...
go test -cover ./...
```

---

## 16. Дополнительные типы и низкоуровневые API

Корневой пакет также экспортирует следующие типы:

| Тип | Назначение |
|---|---|
| `Status` | Alias `cabi.ResponseOpcode` для статусов ответа MMA |
| `HandlerFunc` | Тип обычного request handler: `func(*Context)` |
| `HandlersChain` | Срез `[]HandlerFunc` |
| `H` | Alias `map[string]any`, используемый для JSON-ответов |
| `Option` | Функциональная опция изменения `ServerConfig` |
| `RequestOption` | Alias `cabi.Option` для request/response options |
| `ChannelHandlerFunc` | Тип Channel callback: `func(*ChannelContext)` |
| `ChannelMessage` | Структура исходящего Channel-сообщения (`ReqID`, `Payload`, `Options`) |
| `TokenExtractor` | Функция извлечения JWT из текущего Context |
| `RouteHandler` | Низкоуровневый callback `func(*cabi.Request, *cabi.ResponseBuilder) error`; обычная маршрутизация использует `HandlerFunc` |

`NewContext()` и `NewRequest()` доступны для адаптеров и низкоуровневых интеграций. Обычный прикладной код работает с Context и Request, которые создаёт route adapter MRC.

---

## 17. Структура репозитория

| Путь | Содержимое |
|---|---|
| `api_types.go`, `constants.go`, `errors.go` | Публичные алиасы, статусы и ошибки |
| `config.go`, `options_conf.go`, `tls.go` | Конфигурация сервера, TLS и функциональные опции |
| `engine.go`, `server.go`, `userUseable.go` | Сборка Engine, внутренний lifecycle и единая точка публичного API Engine |
| `low/` | Обёртка над MMA C ABI, нативный Server и ServerHandle |
| `auth/`, `auth/claims/` | AuthManager, JWT, bcrypt, Claims и auth middleware |
| `middleware/` | Logger, Recovery и фасад `Engine.Middleware` |
| `router/` | Маршрутизация, группы и адаптеры callbacks |
| `internal/core/` | Общие реализации Context, Request, ChannelContext и handler contracts |
| `channel.go` | Внутренние методы Engine для отправки Channel-сообщений |
| `examples/FastStart/main.go` | Минимальный пример запуска |
| `go.mod`, `go.sum` | Зависимости Go-модуля |

Дополнительная спецификация формата кадров и C ABI находится в [MMA Network Protocol](https://github.com/Edestuss0/MMA) и в примерах протокольной документации.
