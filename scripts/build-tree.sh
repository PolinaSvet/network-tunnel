#!/bin/bash

# Функция для рекурсивного вывода дерева
print_tree() {
    local dir="$1"
    local prefix="$2"
    local is_last="$3"
    
    # Получаем список файлов и папок, сортируем (папки первыми)
    local items=$(find "$dir" -maxdepth 1 -mindepth 1 ! -name ".*" | sort)
    
    # Считаем количество элементов
    local count=$(echo "$items" | grep -c .)
    local index=0
    
    # Проходим по каждому элементу
    echo "$items" | while IFS= read -r item; do
        index=$((index + 1))
        local is_last_item=$([ $index -eq $count ] && echo "true" || echo "false")
        
        local basename=$(basename "$item")
        local new_prefix="$prefix"
        
        # Выбираем символы для отображения
        if [ "$is_last" = "true" ]; then
            if [ "$is_last_item" = "true" ]; then
                echo "${prefix}└── $basename"
                new_prefix="${prefix}    "
            else
                echo "${prefix}├── $basename"
                new_prefix="${prefix}│   "
            fi
        else
            if [ "$is_last_item" = "true" ]; then
                echo "${prefix}└── $basename"
                new_prefix="${prefix}    "
            else
                echo "${prefix}├── $basename"
                new_prefix="${prefix}│   "
            fi
        fi
        
        # Если это директория, рекурсивно выводим её содержимое
        if [ -d "$item" ]; then
            print_tree "$item" "$new_prefix" "$is_last_item"
        fi
    done
}

# Проверяем аргумент
if [ -z "$1" ]; then
    echo "Ошибка: укажите путь к папке"
    echo "Использование: $0 /путь/к/папке"
    exit 1
fi

if [ ! -d "$1" ]; then
    echo "Ошибка: папка '$1' не существует"
    exit 1
fi

# Выводим имя корневой папки
dirname=$(basename "$1")
echo "$dirname/"

# Вызываем функцию для вывода содержимого
print_tree "$1" "" "true"