# 🔧 Taller Mecánico Bot

Sistema de gestión para talleres mecánicos con integración WhatsApp e IA via OpenRouter.

## Características

- 📱 **WhatsApp**: Comunicación directa con clientes vía WhatsApp
- 🤖 **IA Opcional**: Respuestas inteligentes con múltiples modelos via OpenRouter
- 📅 **Citas**: Agendamiento de servicios
- 🔧 **Estados**: Seguimiento de reparaciones
- 💰 **Cotizaciones**: Solicitudes con fotos
- 🖼️ **Imágenes**: Recepción de fotos para diagnóstico
- 💾 **SQLite**: Base de datos embebida, sin configuración

## ¿Por qué OpenRouter?

- **Una sola API key** para acceder a múltiples modelos (OpenAI, Google, Anthropic, Meta...)
- **Cambio de modelo sin cambiar código** - solo cambia el nombre en config
- **Mejor pricing** en algunos casos
- **No vendor lock-in** - fácil migración

## Requisitos

- Go 1.21 o superior
- SQLite3
- Una cuenta de WhatsApp (para escanear QR)
- (Opcional) API Key de OpenRouter para funciones de IA

## Instalación Rápida

```bash
curl -sSL https://raw.githubusercontent.com/eortizs/taller-mecanico/main/install.sh | bash
```

O manualmente:

```bash
# 1. Clonar
git clone https://github.com/eortizs/taller-mecanico.git
cd taller-mecanico

# 2. Instalar dependencias
go mod download

# 3. Configurar
cp .env.example .env
# Editar .env con tus configuraciones

# 4. Compilar
go build -o taller-bot ./cmd/taller-bot

# 5. Ejecutar
./taller-bot
```

## Configuración

Crear archivo `.env`:

```env
# OpenRouter API Key (obtén en https://openrouter.ai/keys)
OPENROUTER_API_KEY=sk-or-v1-tu-api-key-aqui

# Opcional: Modelo a usar (default: openai/gpt-4o-mini)
# LLM_MODEL=google/gemini-flash-1.5  # Muy económico
# LLM_MODEL=meta-llama/llama-3.1-70b-instruct

# Opcional: Whitelist de números
WHATSAPP_WHITELIST=5215512345678,5215598765432

APP_NAME="Taller El Buen Servicio"
```

### Obtener API Key de OpenRouter

1. Ve a https://openrouter.ai
2. Crea una cuenta (puedes usar GitHub)
3. Ve a "Keys" en el dashboard
4. Crea una nueva API key
5. Copia la key (empieza con `sk-or-v1-`)

## Uso

### Primer inicio

1. Ejecutar `./taller-bot`
2. Escanear el código QR con WhatsApp
3. El bot está listo para recibir mensajes

### Comandos disponibles

Los clientes pueden enviar:

- `ayuda` - Ver comandos disponibles
- `cita` - Agendar cita de servicio
- `estado` - Consultar estado de reparación
- `cotizar` - Solicitar cotización
- (foto) - Enviar imagen para diagnóstico

### Cambiar de modelo de IA

Edita `.env`:

```bash
# Opciones económicas
LLM_MODEL=google/gemini-flash-1.5

# Opciones de calidad
LLM_MODEL=openai/gpt-4o-mini
LLM_MODEL=anthropic/claude-3-haiku

# Sin reiniciar el bot, solo recarga la config
```

## Modelos recomendados

| Modelo | Costo/M tokens | Ideal para |
|--------|----------------|------------|
| `google/gemini-flash-1.5` | $0.075 | Alto volumen, muy económico |
| `openai/gpt-4o-mini` | $0.15 | Balance costo/calidad |
| `meta-llama/llama-3.1-70b` | $0.59 | Calidad alta, precio razonable |
| `anthropic/claude-3-haiku` | $0.25 | Buen contexto, rápido |

## Costos estimados

| Componente | Costo mensual |
|------------|---------------|
| VPS (1 CPU, 1GB RAM) | $5-10 |
| OpenRouter (~500 req/día con gemini-flash) | $2-5 |
| **Total** | **$7-15** |

## Arquitectura

```
taller-mecanico/
├── cmd/taller-bot/      # Entry point
├── pkg/
│   ├── waclient/        # Cliente WhatsApp (whatsmeow)
│   ├── llm/             # Cliente OpenRouter
│   └── models/          # Modelos de datos
├── internal/config/     # Configuración
├── data/                # SQLite + fotos
└── install.sh           # Script de instalación
```

## Roadmap

- [ ] Panel web de administración
- [ ] Notificaciones automáticas de estado
- [ ] Integración con facturación electrónica (CFDI)
- [ ] Reportes y estadísticas
- [ ] App móvil para mecánicos

## Contribuir

1. Fork el repositorio
2. Crea una branch (`git checkout -b feature/nueva-funcionalidad`)
3. Commit (`git commit -am 'Agrega nueva funcionalidad'`)
4. Push (`git push origin feature/nueva-funcionalidad`)
5. Abre un Pull Request

## Licencia

MIT License - ver [LICENSE](LICENSE) para detalles.

## Soporte

- Abre un [issue](https://github.com/eortizs/taller-mecanico/issues) para bugs
- Discusiones en [GitHub Discussions](https://github.com/eortizs/taller-mecanico/discussions)

---

Hecho con ❤️ para talleres mecánicos
