package discord

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"

	"github.com/bwmarrin/discordgo"
	"github.com/henristr/url-shortener/database"
	"github.com/joho/godotenv"
)

var (
	prefix        string
	urlRepository database.UrlRepository
)

func StartServer(urlRepo database.UrlRepository) {
	err := godotenv.Load()
	if err != nil {
		log.Println(err)
	}

	urlRepository = urlRepo

	dg, err := discordgo.New("Bot " + os.Getenv("DISCORD_TOKEN"))
	if err != nil {
		log.Fatal(err)
	}

	dg.AddHandler(messageHandler)

	dg.Open()
	log.Println("Discord Gateway started!")

	sc := make(chan os.Signal, 1)
	signal.Notify(sc, syscall.SIGINT, syscall.SIGTERM, os.Interrupt)
	<-sc

	log.Println("Shutdown")
}

func messageHandler(s *discordgo.Session, m *discordgo.MessageCreate) {
	if m.Author.ID == s.State.User.ID {
		return
	}

	args := strings.Split(m.Content, " ")
	prefix = os.Getenv("PREFIX")

	if args[0] != prefix {
		return
	}

	if len(args) > 1 {
		if args[1] == "ping" {
			s.ChannelMessageSend(m.ChannelID, "pong")
		}

		if args[1] == "list" {
			urls, err := urlRepository.GetUrls()
			if err != nil {
				log.Println(err)
				s.ChannelMessageSend(m.ChannelID, "Error while loading URLs")
				return
			}

			if len(urls) == 0 {
				s.ChannelMessageSend(m.ChannelID, "no URLs saved")
				return
			}

			baseURL := os.Getenv("BASE_URL")

			var b strings.Builder
			for _, url := range urls {
				fmt.Fprintf(&b, "`%d` %s/%s → %s\n",
					url.Id, baseURL, url.Path, url.Url)
			}

			embed := &discordgo.MessageEmbed{
				Title:       "Saved URLs",
				Description: b.String(),
				Color:       0x5865F2,
				Footer:      &discordgo.MessageEmbedFooter{Text: fmt.Sprintf("%d entries", len(urls))},
			}

			s.ChannelMessageSendEmbed(m.ChannelID, embed)
		}

		if args[1] == "add" {
			switch len(args) {
			case 4:
				url := database.Url{
					Path: args[2],
					Url:  args[3],
				}

				if existingUrl, _ := urlRepository.ValidateUrl(url.Path); existingUrl != "" {
					s.ChannelMessageSend(m.ChannelID, "URL already existing")
					return
				}

				err := urlRepository.AddUrl(url)
				if err != nil {
					s.ChannelMessageSend(m.ChannelID, fmt.Sprintf("Error while creating url: %s", err))
				} else {
					s.ChannelMessageSend(m.ChannelID, fmt.Sprintf("Your new URL is: %s/%s", os.Getenv("BASE_URL"), url.Path))
				}

			case 3:
				url := database.Url{
					Path: generatePath(),
					Url:  args[2],
				}

				if existingUrl, _ := urlRepository.ValidateUrl(url.Path); existingUrl != "" {
					s.ChannelMessageSend(m.ChannelID, "URL already existing")
					return
				}

				err := urlRepository.AddUrl(url)
				if err != nil {
					s.ChannelMessageSend(m.ChannelID, fmt.Sprintf("Error while creating url: %s", err))
				} else {
					s.ChannelMessageSend(m.ChannelID, fmt.Sprintf("Your new URL is: %s/%s", os.Getenv("BASE_URL"), url.Path))
				}
			}
		}

		if args[1] == "delete" || args[1] == "del" || args[1] == "rm" {
			for _, idStr := range args[2:] {
				id, err := strconv.Atoi(idStr)
				if err != nil {
					log.Println(err)
					s.ChannelMessageSend(m.ChannelID, err.Error())
					return
				}

				err = urlRepository.DeleteUrl(id)
				if err != nil {
					log.Println(err)
					s.ChannelMessageSend(m.ChannelID, err.Error())
					return
				}
			}
			s.ChannelMessageSend(m.ChannelID, "Success")
		}
	} else {
		return
	}
}

func generatePath() string {
	b := make([]byte, 4)
	rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)[:5]
}
