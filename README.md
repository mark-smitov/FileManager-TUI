# TUI File Manager

![Go](https://img.shields.io/badge/Go-1.24-00ADD8?logo=go)
![Author](https://img.shields.io/badge/author-vksmitov-blue)

Файловый менеджер в терминале на Go.

## Возможности

- навигация по файловой системе
- копирование, вырезание, вставка
- удаление с подтверждением
- архивация в zip/tar
- распаковка zip, tar, gz, bz2, xz, 7z, rar
- vim-стиль управления

## Управление

- стрелки / k/j — навигация
- enter / l — открыть
- backspace / h — назад
- space — выделить
- c — копировать
- x — вырезать
- v — вставить
- d — удалить
- a — архивировать
- u — распаковать
- q / ctrl+c — выход

## Сборка

```
go build -o fm
```

зависимости: bubbletea, lipgloss, mholt/archives
