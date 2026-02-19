# 🔧 Taller Mecánico Bot

Sistema de gestión para talleres mecánicos con integración WhatsApp e IA.

## Características

- 📱 **WhatsApp**: Comunicación directa con clientes vía WhatsApp
- 🤖 **IA Opcional**: Respuestas inteligentes con GPT-4o Mini
- 📅 **Citas**: Agendamiento de servicios
- 🔧 **Estados**: Seguimiento de reparaciones
- 💰 **Cotizaciones**: Solicitudes con fotos
- 🖼️ **Imágenes**: Recepción de fotos para diagnóstico
- 💾 **SQLite**: Base de datos embebida, sin configuración

## Requisitos

- Go 1.21 o superior
- SQLite3
- Una cuenta de WhatsApp (para escanear QR)
- (Opcional) API Key de OpenAI para funciones de IA

## Instación Rápida

```bash
curl -sSL https://raw.githubusercontent.com/tuuser/taller-mecanico/main/install.sh | bash
```

O manualmente:

```bash
# 1. Clonar
git clone https://github.com/tuuser/taller-mecanico.git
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
# Opcional: OpenAI para funciones de IA
OPENAI_API_KEY=sk-tu-api-key-aqui

# Opcional: Whitelist de números (separados por coma)
WHATSAPP_WHITELIST=5215512345678,5215598765432

# Configuración
APP_NAME="Taller El Buen Servicio"
APP_TIMEZONE="America/Mexico_City"
```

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

### Ejemplos de conversación

**Agendar cita:**
```
Cliente: cita 25/02 10:00 cambio de aceite
Bot: ✅ Cita registrada para el 25/02 a las 10:00. Te confirmamos en breve.
```

**Consultar estado:**
```
Cliente: estado
Bot: 🔧 *Estado de tu vehículo*
Vehículo: Honda Civic 2020
Estado: En diagnóstico
ETA: 2 horas
```

**Con IA habilitada:**
```
Cliente: Mi carro hace un ruido raro al frenar
Bot: 🔧 Entiendo tu preocupación. Los ruidos al frenar pueden indicar varias cosas, desde balatas desgastadas hasta problemas en los discos de freno. Para diagnosticarlo correctamente, uno de nuestros mecánicos necesita revisar el vehículo. ¿Puedes traerlo esta semana?
```

## Arquitectura

```
taller-mecanico/
├── cmd/taller-bot/      # Entry point
├── pkg/
│   ├── waclient/        # Cliente WhatsApp (whatsmeow)
│   ├── llm/             # Cliente OpenAI
│   └── models/          # Modelos de datos
├── internal/
│   └── config/          # Configuración
├── data/                # SQLite + fotos
└── install.sh           # Script de instalación
```

## Costos estimados

| Componente | Costo mensual |
|------------|---------------|
| VPS (1 CPU, 1GB RAM) | $5-10 |
| OpenAI GPT-4o Mini (500 req/día) | $5-10 |
| **Total** | **$10-20** |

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

- Abre un [issue](https://github.com/tuuser/taller-mecanico/issues) para bugs
- Discusiones en [GitHub Discussions](https://github.com/tuuser/taller-mecanico/discussions)

---

Hecho con ❤️ para talleres mecánicos
