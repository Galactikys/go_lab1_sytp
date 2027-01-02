# Лабораторная работа № 1. Воспроизводимое окружение Go в ОС Альт

Дисциплина «Специализированные языки и технологии программирования».

## Лабораторные работы по Go

| ЛР | Тема | Материалы | Код |
| --- | --- | --- | --- |
| 1 | Воспроизводимое окружение Go в ОС Альт | [Данные стенда](https://github.com/Galactikys/go_lab1_sytp/tree/9d42229357be4a341201bf14d6fe84861c29e7df/evidence) | [ЛР1](https://github.com/Galactikys/go_lab1_sytp/tree/9d42229357be4a341201bf14d6fe84861c29e7df) |
| 2 | Модульная архитектура, интерфейсы и обработка ошибок | [Результаты проверки](https://github.com/Galactikys/au_guard/tree/lab02/evidence/lab02) | [lab02](https://github.com/Galactikys/au_guard/tree/lab02) |
| 3 | Потоковый CLI для событий JSONL | [Результаты проверки](https://github.com/Galactikys/au_guard/tree/lab03/evidence/lab03) | [lab03](https://github.com/Galactikys/au_guard/tree/lab03) |
| 4 | Ограниченный конкурентный конвейер | [Результаты проверки](https://github.com/Galactikys/au_guard/tree/lab04/evidence/lab04) | [lab04](https://github.com/Galactikys/au_guard/tree/lab04) |
| 5 | Гонки, зависания и штатная остановка | [Результаты проверки](https://github.com/Galactikys/au_guard/tree/lab05/evidence/lab05) | [lab05](https://github.com/Galactikys/au_guard/tree/lab05) |
| 6 | Безопасное чтение и атомарная запись файлов | [Результаты проверки](https://github.com/Galactikys/au_guard/tree/lab06/evidence/lab06) | [lab06](https://github.com/Galactikys/au_guard/tree/lab06) |
| 7 | Безопасный запуск внешнего процесса | [Результаты проверки](https://github.com/Galactikys/au_guard/tree/lab07/evidence/lab07) | [lab07](https://github.com/Galactikys/au_guard/tree/lab07) |
| 8 | Защищённый HTTP API для приёма событий | [Результаты проверки](https://github.com/Galactikys/au_guard/tree/lab08/evidence/lab08) | [lab08](https://github.com/Galactikys/au_guard/tree/lab08) |
| 9 | Аутентификация, роли и подтверждение опасных действий | [Результаты проверки](https://github.com/Galactikys/au_guard/tree/lab09/evidence/lab09) | [lab09](https://github.com/Galactikys/au_guard/tree/lab09) |
| 10 | SQLite, транзакции и долговременный аудит | [Результаты проверки](https://github.com/Galactikys/au_guard/tree/lab10/evidence/lab10) | [lab10](https://github.com/Galactikys/au_guard/tree/lab10) |

## Цель ЛР1

Цель работы — проверить, что повторная сборка программы из чистой копии репозитория даёт побайтово идентичный исполняемый файл.

## Стенд

Подготовлена виртуальная машина с ALT Workstation 11.1 (x86_64) и репозиториями ветки p11. Для работы выделены два виртуальных ядра, 8 ГБ оперативной памяти и диск на 40 ГиБ.

## Установка

Для сборки используется ветка p11. От имени администратора выполните

```bash
apt-get update
apt-get install golang git-core gcc glibc-devel
```

## Проверка

Утилита `standcheck` выводит платформу сборки и версию Go. Из корня репозитория под обычным пользователем запустите

```bash
bash scripts/check.sh
./bin/standcheck
```

Сценарий сверяет вывод `go version` с `toolchain.txt`, проверяет форматирование, запускает `go vet` и тесты, затем собирает программу с новым кешем. При успехе он выводит `CHECK OK`. Ожидаемый вывод программы

```text
standcheck: ready (linux/amd64)
toolchain: go1.27.5-X:nodwarf5
```

Для повторной сборки используйте ту же версию Go и тот же сценарий. В каталоге `evidence/` сохранены параметры ОС, источники APT, версии RPM-пакетов и настройки Go. Состав пакетов в p11 может измениться со временем.
