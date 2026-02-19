package waclient

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/store/sqlstore"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
	waLog "go.mau.fi/whatsmeow/util/log"
	"google.golang.org/protobuf/proto"
	_ "github.com/mattn/go-sqlite3"
)

// Config configuración del cliente
type Config struct {
	DBPath        string
	Whitelist     []string
	AutoReconnect bool
}

// Cliente WhatsApp
type Client struct {
	config    Config
	waClient  *whatsmeow.Client
	store     *sqlstore.Container
	commands  map[string]CommandHandler
	onMessage []MessageHandler
	onImage   []ImageHandler
}

// CommandHandler función para manejar comandos
type CommandHandler func(Context) error

// MessageHandler función para manejar mensajes
type MessageHandler func(Message)

// ImageHandler función para manejar imágenes
type ImageHandler func(ImageMessage)

// Context contexto de un mensaje recibido
type Context struct {
	Message Message
	client  *Client
}

// Message representa un mensaje recibido
type Message struct {
	ID      string
	Sender  string
	Content string
	IsGroup bool
}

// ImageMessage representa una imagen recibida
type ImageMessage struct {
	ID     string
	Sender string
	Data   []byte
	Caption string
}

// Save guarda la imagen en un directorio
func (img ImageMessage) Save(dir string) error {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	filename := filepath.Join(dir, img.ID+".jpg")
	return os.WriteFile(filename, img.Data, 0644)
}

// New crea un nuevo cliente
func New(cfg Config) (*Client, error) {
	if cfg.DBPath == "" {
		cfg.DBPath = "./whatsapp.db"
	}

	// Asegurar que el directorio existe
	dir := filepath.Dir(cfg.DBPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("error creando directorio: %w", err)
	}

	dbLog := waLog.Stdout("Database", "WARN", true)
	container, err := sqlstore.New("sqlite3", "file:"+cfg.DBPath+"?_foreign_keys=on", dbLog)
	if err != nil {
		return nil, fmt.Errorf("error creando store: %w", err)
	}

	deviceStore, err := container.GetFirstDevice()
	if err != nil {
		return nil, fmt.Errorf("error obteniendo device: %w", err)
	}

	clientLog := waLog.Stdout("Client", "WARN", true)
	waClient := whatsmeow.NewClient(deviceStore, clientLog)

	c := &Client{
		config:   cfg,
		waClient: waClient,
		store:    container,
		commands: make(map[string]CommandHandler),
	}

	waClient.AddEventHandler(c.handleEvent)

	return c, nil
}

// Connect conecta a WhatsApp
func (c *Client) Connect() error {
	if c.waClient.Store.ID == nil {
		// Necesita emparejamiento
		qrChan, _ := c.waClient.GetQRChannel(context.Background())
		err := c.waClient.Connect()
		if err != nil {
			return err
		}

		for evt := range qrChan {
			if evt.Event == "code" {
				fmt.Println("\n📱 Escanea este QR con WhatsApp:")
				fmt.Println(evt.Code)
				fmt.Println("\nEsperando conexión...")
			} else if evt.Event == "success" {
				fmt.Println("✅ Conectado exitosamente")
			}
		}
	} else {
		// Ya emparejado
		return c.waClient.Connect()
	}

	return nil
}

// Disconnect desconecta
func (c *Client) Disconnect() {
	c.waClient.Disconnect()
}

// SendText envía mensaje de texto
func (c *Client) SendText(to, text string) error {
	jid, err := types.ParseJID(to)
	if err != nil {
		return err
	}

	_, err = c.waClient.SendMessage(context.Background(), jid, &waE2E.Message{
		Conversation: proto.String(text),
	})
	return err
}

// RegisterCommand registra un comando
func (c *Client) RegisterCommand(name string, handler CommandHandler) {
	c.commands[name] = handler
}

// OnMessage registra un handler de mensajes
func (c *Client) OnMessage(handler MessageHandler) {
	c.onMessage = append(c.onMessage, handler)
}

// OnImage registra un handler de imágenes
func (c *Client) OnImage(handler ImageHandler) {
	c.onImage = append(c.onImage, handler)
}

// Reply envía respuesta al remitente del mensaje actual
func (ctx Context) Reply(text string) error {
	return ctx.client.SendText(ctx.Message.Sender, text)
}

// Args devuelve los argumentos del comando
func (ctx Context) Args() []string {
	parts := strings.Fields(ctx.Message.Content)
	if len(parts) > 1 {
		return parts[1:]
	}
	return nil
}

func (c *Client) handleEvent(evt interface{}) {
	switch v := evt.(type) {
	case *events.Message:
		c.handleMessage(v)
	}
}

func (c *Client) handleMessage(msg *events.Message) {
	sender := msg.Info.Sender.String()

	// Verificar whitelist
	if c.config.WhitelistEnabled && !c.isWhitelisted(sender) {
		fmt.Printf("Mensaje de número no autorizado: %s\n", sender)
		return
	}

	// Procesar imagen
	if img := msg.Message.GetImageMessage(); img != nil {
		data, err := c.waClient.Download(img)
		if err != nil {
			fmt.Printf("Error descargando imagen: %v\n", err)
			return
		}

		imageMsg := ImageMessage{
			ID:      msg.Info.ID,
			Sender:  sender,
			Data:    data,
			Caption: img.GetCaption(),
		}

		for _, handler := range c.onImage {
			handler(imageMsg)
		}
		return
	}

	// Procesar texto
	content := msg.Message.GetConversation()
	if content == "" {
		content = msg.Message.GetExtendedTextMessage().GetText()
	}

	message := Message{
		ID:      msg.Info.ID,
		Sender:  sender,
		Content: content,
		IsGroup: msg.Info.IsGroup,
	}

	// Llamar handlers de mensaje
	for _, handler := range c.onMessage {
		handler(message)
	}

	// Procesar comandos
	if len(content) > 0 && (content[0] == '/' || content[0] == '!') {
		parts := strings.Fields(content)
		if len(parts) > 0 {
			cmd := strings.TrimPrefix(parts[0], "/")
			cmd = strings.TrimPrefix(cmd, "!")

			if handler, ok := c.commands[cmd]; ok {
				ctx := Context{Message: message, client: c}
				if err := handler(ctx); err != nil {
					fmt.Printf("Error ejecutando comando %s: %v\n", cmd, err)
				}
			}
		}
	}
}

func (c *Client) isWhitelisted(number string) bool {
	for _, w := range c.config.Whitelist {
		if strings.Contains(number, w) {
			return true
		}
	}
	return false
}
