## Задача

Повторить шаги из задачи `09-gin-students-route`, а затем добавить маршрут `GET /students/:index`, который возвращает одного конкретного студента по его индексу (например: `/students/0`).

⏱ время на выполнение: _20 минут_  
📶 сложность: <font color="#FF6617">_выше среднего_</font>

## Требования

1. Создай пустую папку проекта и перейди в неё.
2. Инициализируй модуль: `go mod init <module_path>`.
3. Повтори ВСЕ шаги предыдущей задачи (`09-gin-students-route`)
4. Добавь маршрут `GET /students/:index`, который возвращает JSON одного студента по индексу:
   - Получи параметр пути: `index := c.Param("index")`.
   - Преобразуй строку в число: `i, err := strconv.Atoi(index)`.
   - Если преобразование не удалось — верни `400 Bad Request` и JSON с ошибкой.
   - Если `i < 0` или `i >= len(students.Students)` — верни `404 Not Found` и JSON с ошибкой.
   - Иначе верни `200 OK` и объект студента: `students.Students[i]`.
5. Перезапусти приложение и проверь маршруты:
   - `GET http://localhost:8080/students` — массив студентов.
   - `GET http://localhost:8080/students/0` — объект первого студента.
   - `GET http://localhost:8080/students/999` — `404` (нет такого индекса).
   - `GET http://localhost:8080/students/abc` — `400` (некорректный индекс).

## Важно

- Индексация начинается с нуля: `/students/0` — первый элемент массива.

## Подсказка по структуре проекта

```
project-root/
  go.mod
  main.go                 <- инициализация Gin, маршруты GET /students и GET /students/:index
  students/
    students.go           <- тип Student с json‑тегами
    data.go               <- переменная Students (срез []Student)
```

## Документация

- Параметры пути в Gin: [Routing — Path parameters](https://gin-gonic.com/en/docs/examples/param-in-path/)
- Преобразование строки в число: [strconv.Atoi](https://pkg.go.dev/strconv#Atoi)
