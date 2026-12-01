package bot

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/bwmarrin/discordgo"
	"github.com/khiemnguyen15/dokploy-app-controller/internal/config"
	"github.com/khiemnguyen15/dokploy-app-controller/internal/dokploy"
)

type Controller struct {
	config  config.Config
	dokploy *dokploy.Client
}

func New(cfg config.Config, client *dokploy.Client) *Controller {
	return &Controller{config: cfg, dokploy: client}
}

func (c *Controller) Run(ctx context.Context) error {
	session, err := discordgo.New("Bot " + c.config.DiscordBotToken)
	if err != nil {
		return fmt.Errorf("create Discord session: %w", err)
	}
	session.Identify.Intents = discordgo.IntentsGuilds
	session.AddHandler(c.onInteraction)
	if err := session.Open(); err != nil {
		return fmt.Errorf("open Discord session: %w", err)
	}
	defer session.Close()

	for _, command := range commands {
		if _, err := session.ApplicationCommandCreate(c.config.DiscordApplicationID, c.config.DiscordGuildID, command); err != nil {
			return fmt.Errorf("register /%s command: %w", command.Name, err)
		}
	}
	log.Printf("registered %d commands in Discord guild %s", len(commands), c.config.DiscordGuildID)

	<-ctx.Done()
	return nil
}

var commands = []*discordgo.ApplicationCommand{
	{Name: "status", Description: "Show the Dokploy-reported status of the Compose project"},
	{Name: "redeploy", Description: "Request a redeploy of the Compose project"},
	{Name: "stop", Description: "Stop the Compose project after confirmation"},
	{Name: "start", Description: "Start the Compose project"},
}

func (c *Controller) onInteraction(s *discordgo.Session, event *discordgo.InteractionCreate) {
	i := event.Interaction
	userID := interactionUserID(i)
	if _, allowed := c.config.DiscordAllowedUserIDs[userID]; !allowed {
		c.respondPrivate(s, i, "You are not allowed to control this Compose project.")
		return
	}
	if i.GuildID != c.config.DiscordGuildID {
		c.respondPrivate(s, i, "This bot only accepts commands in its configured server.")
		return
	}

	switch i.Type {
	case discordgo.InteractionApplicationCommand:
		c.handleCommand(s, i)
	case discordgo.InteractionMessageComponent:
		c.handleComponent(s, i, userID)
	}
}

func (c *Controller) handleCommand(s *discordgo.Session, i *discordgo.Interaction) {
	switch i.ApplicationCommandData().Name {
	case "status":
		c.runAction(s, i, func(ctx context.Context) (string, error) {
			compose, err := c.dokploy.Status(ctx)
			if err != nil {
				return "", err
			}
			if compose.Name != "" {
				return fmt.Sprintf("Dokploy reports %s status: %s.", compose.Name, compose.ComposeStatus), nil
			}
			return "Dokploy reports Compose status: " + compose.ComposeStatus + ".", nil
		})
	case "redeploy":
		c.runAction(s, i, func(ctx context.Context) (string, error) {
			return "Dokploy accepted the redeploy request.", c.dokploy.Redeploy(ctx)
		})
	case "start":
		c.runAction(s, i, func(ctx context.Context) (string, error) {
			return "Dokploy accepted the start request.", c.dokploy.Start(ctx)
		})
	case "stop":
		c.confirmStop(s, i, interactionUserID(i))
	default:
		c.respondPrivate(s, i, "Unknown command.")
	}
}

func (c *Controller) runAction(s *discordgo.Session, i *discordgo.Interaction, action func(context.Context) (string, error)) {
	if err := s.InteractionRespond(i, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseDeferredChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{Flags: discordgo.MessageFlagsEphemeral},
	}); err != nil {
		log.Printf("defer Discord response: %v", err)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	content, err := action(ctx)
	if err != nil {
		log.Printf("Dokploy request failed: %v", err)
		content = "Dokploy could not complete the request. Check the bot logs or Dokploy status."
	}
	if _, err := s.InteractionResponseEdit(i, &discordgo.WebhookEdit{Content: &content}); err != nil {
		log.Printf("edit Discord response: %v", err)
	}
}

func (c *Controller) confirmStop(s *discordgo.Session, i *discordgo.Interaction, userID string) {
	components := []discordgo.MessageComponent{
		discordgo.ActionsRow{Components: []discordgo.MessageComponent{
			discordgo.Button{Label: "Stop Compose project", Style: discordgo.DangerButton, CustomID: "stop:confirm:" + userID},
			discordgo.Button{Label: "Cancel", Style: discordgo.SecondaryButton, CustomID: "stop:cancel:" + userID},
		}},
	}
	if err := s.InteractionRespond(i, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Content:    "Stop the configured Compose project?",
			Flags:      discordgo.MessageFlagsEphemeral,
			Components: components,
		},
	}); err != nil {
		log.Printf("send stop confirmation: %v", err)
	}
}

func (c *Controller) handleComponent(s *discordgo.Session, i *discordgo.Interaction, userID string) {
	parts := strings.Split(i.MessageComponentData().CustomID, ":")
	if len(parts) != 3 || parts[0] != "stop" {
		c.respondPrivate(s, i, "This confirmation is invalid or expired.")
		return
	}
	if parts[2] != userID {
		c.respondPrivate(s, i, "Only the person who requested this action can confirm it.")
		return
	}
	if parts[1] == "cancel" {
		if err := s.InteractionRespond(i, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseUpdateMessage,
			Data: &discordgo.InteractionResponseData{Content: "Stop cancelled.", Components: []discordgo.MessageComponent{}},
		}); err != nil {
			log.Printf("update cancelled confirmation: %v", err)
		}
		return
	}
	if parts[1] != "confirm" {
		c.respondPrivate(s, i, "This confirmation is invalid or expired.")
		return
	}
	if err := s.InteractionRespond(i, &discordgo.InteractionResponse{Type: discordgo.InteractionResponseDeferredMessageUpdate}); err != nil {
		log.Printf("defer stop confirmation: %v", err)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	content := "Dokploy accepted the stop request."
	if err := c.dokploy.Stop(ctx); err != nil {
		log.Printf("Dokploy stop request failed: %v", err)
		content = "Dokploy could not complete the stop request. Check the bot logs or Dokploy status."
	}
	components := []discordgo.MessageComponent{}
	if _, err := s.InteractionResponseEdit(i, &discordgo.WebhookEdit{Content: &content, Components: &components}); err != nil {
		log.Printf("edit stop confirmation: %v", err)
	}
}

func (c *Controller) respondPrivate(s *discordgo.Session, i *discordgo.Interaction, message string) {
	if err := s.InteractionRespond(i, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{Content: message, Flags: discordgo.MessageFlagsEphemeral},
	}); err != nil {
		log.Printf("send private Discord response: %v", err)
	}
}

func interactionUserID(i *discordgo.Interaction) string {
	if i.Member != nil && i.Member.User != nil {
		return i.Member.User.ID
	}
	if i.User != nil {
		return i.User.ID
	}
	return ""
}
