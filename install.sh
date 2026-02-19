#!/bin/bash
#
# install.sh - Script de instalación para Taller Mecánico Bot
# Uso: curl -sSL https://raw.githubusercontent.com/tuuser/taller-mecanico/main/install.sh | bash
#

set -e

# Colores
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Configuración
REPO_URL="https://github.com/tuuser/taller-mecanico"
INSTALL_DIR="$HOME/taller-mecanico"
GO_MIN_VERSION="1.21"

print_banner() {
    echo -e "${BLUE}"
    echo "╔══════════════════════════════════════════════════════════════╗"
    echo "║                                                              ║"
    echo "║     🔧 TALLER MECÁNICO BOT - Instalador                      ║"
    echo "║     Sistema de gestión con WhatsApp + IA                     ║"
    echo "║                                                              ║"
    echo "╚══════════════════════════════════════════════════════════════╝"
    echo -e "${NC}"
}

log_info() {
    echo -e "${BLUE}[INFO]${NC} $1"
}

log_success() {
    echo -e "${GREEN}[OK]${NC} $1"
}

log_warn() {
    echo -e "${YELLOW}[WARN]${NC} $1"
}

log_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

check_go() {
    log_info "Verificando instalación de Go..."
    
    if ! command -v go &> /dev/null; then
        log_error "Go no está instalado"
        echo ""
        echo "Por favor instala Go $GO_MIN_VERSION o superior:"
        echo "  Ubuntu/Debian: sudo apt install golang-go"
        echo "  macOS: brew install go"
        echo "  O descarga desde: https://go.dev/dl/"
        exit 1
    fi
    
    GO_VERSION=$(go version | grep -o 'go[0-9.]*' | head -1 | sed 's/go//')
    log_success "Go $GO_VERSION detectado"
}

check_git() {
    log_info "Verificando Git..."
    
    if ! command -v git &> /dev/null; then
        log_error "Git no está instalado"
        exit 1
    fi
    
    log_success "Git detectado"
}

install_dependencies() {
    log_info "Instalando dependencias del sistema..."
    
    # Detectar sistema operativo
    if [[ "$OSTYPE" == "linux-gnu"* ]]; then
        # Linux
        if command -v apt-get &> /dev/null; then
            # Debian/Ubuntu
            sudo apt-get update
            sudo apt-get install -y gcc sqlite3
        elif command -v yum &> /dev/null; then
            # RHEL/CentOS
            sudo yum install -y gcc sqlite
        elif command -v pacman &> /dev/null; then
            # Arch
            sudo pacman -S --noconfirm gcc sqlite
        fi
    elif [[ "$OSTYPE" == "darwin"* ]]; then
        # macOS
        if command -v brew &> /dev/null; then
            brew install sqlite3 || true
        fi
    fi
    
    log_success "Dependencias instaladas"
}

download_project() {
    log_info "Descargando proyecto..."
    
    if [ -d "$INSTALL_DIR" ]; then
        log_warn "El directorio $INSTALL_DIR ya existe"
        read -p "¿Deseas sobrescribirlo? (s/N): " -n 1 -r
        echo
        if [[ $REPLY =~ ^[Ss]$ ]]; then
            rm -rf "$INSTALL_DIR"
        else
            log_info "Usando directorio existente"
            return
        fi
    fi
    
    # Clonar o descargar
    if command -v git &> /dev/null; then
        git clone "$REPO_URL.git" "$INSTALL_DIR"
    else
        # Descargar como zip
        curl -sL "$REPO_URL/archive/main.zip" -o /tmp/taller-mecanico.zip
        unzip -q /tmp/taller-mecanico.zip -d /tmp/
        mv /tmp/taller-mecanico-main "$INSTALL_DIR"
        rm /tmp/taller-mecanico.zip
    fi
    
    log_success "Proyecto descargado en $INSTALL_DIR"
}

setup_environment() {
    log_info "Configurando entorno..."
    
    cd "$INSTALL_DIR"
    
    # Crear .env si no existe
    if [ ! -f ".env" ]; then
        cat > .env << 'EOF'
# WhatsApp (requerido)
# No necesita API key, la sesión se guarda en SQLite

# OpenAI - Para funciones de IA (opcional)
OPENAI_API_KEY=sk-tu-api-key-aqui

# Configuración de la app
APP_NAME="Taller Mecánico"
APP_TIMEZONE="America/Mexico_City"
EOF
        log_warn "Por favor edita el archivo .env con tus configuraciones"
    fi
    
    # Descargar dependencias Go
    log_info "Descargando dependencias Go..."
    go mod download
    
    log_success "Entorno configurado"
}

build_project() {
    log_info "Compilando proyecto..."
    
    cd "$INSTALL_DIR"
    
    # Compilar
    go build -o taller-bot ./cmd/taller-bot
    
    log_success "Proyecto compilado: ./taller-bot"
}

setup_database() {
    log_info "Inicializando base de datos..."
    
    cd "$INSTALL_DIR"
    
    # Crear directorio para datos
    mkdir -p data
    
    # Inicializar SQLite (las tablas se crean automáticamente al iniciar)
    log_success "Base de datos lista"
}

create_systemd_service() {
    log_info "Configurando servicio del sistema..."
    
    if command -v systemctl &> /dev/null; then
        # Crear servicio systemd
        SERVICE_FILE="$HOME/.config/systemd/user/taller-bot.service"
        mkdir -p "$HOME/.config/systemd/user"
        
        cat > "$SERVICE_FILE" << EOF
[Unit]
Description=Taller Mecánico Bot
After=network.target

[Service]
Type=simple
WorkingDirectory=$INSTALL_DIR
ExecStart=$INSTALL_DIR/taller-bot
Restart=always
RestartSec=5
Environment=HOME=$HOME

[Install]
WantedBy=default.target
EOF
        
        # Recargar systemd
        systemctl --user daemon-reload
        
        log_success "Servicio creado: systemctl --user start taller-bot"
        log_info "Para iniciar: systemctl --user start taller-bot"
        log_info "Para habilitar inicio automático: systemctl --user enable taller-bot"
    else
        log_warn "systemd no disponible. Podrás ejecutar manualmente con: ./taller-bot"
    fi
}

print_next_steps() {
    echo ""
    echo -e "${GREEN}╔══════════════════════════════════════════════════════════════╗${NC}"
    echo -e "${GREEN}║                    ¡INSTALACIÓN COMPLETA!                    ║${NC}"
    echo -e "${GREEN}╚══════════════════════════════════════════════════════════════╝${NC}"
    echo ""
    echo -e "${BLUE}Próximos pasos:${NC}"
    echo ""
    echo "1. ${YELLOW}Configurar API keys:${NC}"
    echo "   cd $INSTALL_DIR"
    echo "   nano .env"
    echo ""
    echo "2. ${YELLOW}Iniciar el bot por primera vez:${NC}"
    echo "   ./taller-bot"
    echo ""
    echo "3. ${YELLOW}Escanear el código QR${NC} con tu teléfono WhatsApp"
    echo ""
    echo "4. ${YELLOW}Probar comandos:${NC}"
    echo "   Envía 'ayuda' al número de WhatsApp"
    echo ""
    echo -e "${BLUE}Documentación:${NC} https://github.com/tuuser/taller-mecanico/wiki"
    echo -e "${BLUE}Soporte:${NC} abre un issue en GitHub"
    echo ""
}

main() {
    print_banner
    
    check_go
    check_git
    install_dependencies
    download_project
    setup_environment
    build_project
    setup_database
    create_systemd_service
    
    print_next_steps
}

# Ejecutar
main "$@"
