#!/bin/bash

# Script para eliminar carpetas bin/ y obj/ recursivamente
# Compatible con macOS, Linux y Windows (con WSL o Git Bash)

# Colores para la salida
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Función para confirmar antes de eliminar
confirm_delete() {
    read -p "¿Estás seguro de que quieres eliminar todas las carpetas bin/ y obj/? (y/n) " -n 1 -r
    echo
    if [[ ! $REPLY =~ ^[Yy]$ ]]; then
        echo -e "${YELLOW}Operación cancelada. No se eliminó ningún archivo.${NC}"
        exit 1
    fi
}

# Verificar si estamos en el directorio correcto
current_dir=$(pwd)
echo -e "${YELLOW}Directorio actual: ${current_dir}${NC}"
echo -e "${YELLOW}Este script buscará y eliminará todas las carpetas bin/ y obj/ en este directorio y sus subdirectorios.${NC}"

# Pedir confirmación
confirm_delete

# Contadores para estadísticas
bin_count=0
obj_count=0
error_count=0

# Buscar y eliminar carpetas bin/
echo -e "${YELLOW}Eliminando carpetas bin/...${NC}"
while IFS= read -r -d '' dir; do
    echo "Eliminando: $dir"
    rm -rf "$dir" && ((bin_count++)) || ((error_count++))
done < <(find . -type d -name "bin" -print0)

# Buscar y eliminar carpetas obj/
echo -e "${YELLOW}Eliminando carpetas obj/...${NC}"
while IFS= read -r -d '' dir; do
    echo "Eliminando: $dir"
    rm -rf "$dir" && ((obj_count++)) || ((error_count++))
done < <(find . -type d -name "obj" -print0)

# Mostrar resultados
echo -e "${GREEN}Operación completada.${NC}"
echo -e "Carpetas bin/ eliminadas: ${GREEN}${bin_count}${NC}"
echo -e "Carpetas obj/ eliminadas: ${GREEN}${obj_count}${NC}"
if [ $error_count -gt 0 ]; then
    echo -e "${RED}Errores durante la eliminación: ${error_count}${NC}"
fi