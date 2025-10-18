package handlers

import (
	"fmt"
	"log"
	"regexp"
	"strings"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func HandleMessage(bot *tgbotapi.BotAPI, message *tgbotapi.Message) {
	if message.Command() == "start" {
		sendWelcomeMessage(bot, message.Chat.ID)
		return
	}

	phoneNumber := extractPhoneNumber(message.Text)
	if phoneNumber != "" {
		sendContact(bot, message.Chat.ID, phoneNumber)
		return
	}

	msg := tgbotapi.NewMessage(message.Chat.ID, 
		"📱 Iltimos, telefon raqamini yuboring.\n\n"+
		"Formatlar:\n"+
		"• +998901234567\n"+
		"• 901234567\n"+
		"• 90 123 45 67\n"+
		"• (90) 123-45-67")
	
	if _, err := bot.Send(msg); err != nil {
		log.Printf("Error sending message: %v", err)
	}
}

func sendWelcomeMessage(bot *tgbotapi.BotAPI, chatID int64) {
	welcomeText := `👋 Salom! Men telefon raqami orqali kontakt yuboruvchi botman.

📱 Menga istalgan formatda telefon raqami yuboring:
• +998901234567
• 901234567
• 90 123 45 67
• (90) 123-45-67

Men sizga o'sha raqamning kontaktini yuboraman.`

	msg := tgbotapi.NewMessage(chatID, welcomeText)
	msg.ParseMode = "HTML"
	
	if _, err := bot.Send(msg); err != nil {
		log.Printf("Error sending welcome message: %v", err)
	}
}

func extractPhoneNumber(text string) string {
	re := regexp.MustCompile(`[^\d+]`)
	cleaned := re.ReplaceAllString(text, "")
	
	if len(cleaned) < 7 {
		return ""
	}
	
	if strings.HasPrefix(cleaned, "998") && len(cleaned) == 12 {
		return "+" + cleaned
	}
	
	if strings.HasPrefix(cleaned, "9") && len(cleaned) == 9 {
		return "+998" + cleaned
	}
	
	if strings.HasPrefix(cleaned, "+") && len(cleaned) >= 10 {
		return cleaned
	}
	
	if len(cleaned) == 7 {
		return "+99871" + cleaned
	}
	
	if strings.HasPrefix(cleaned, "71") && len(cleaned) == 9 {
		return "+998" + cleaned
	}
	
	// For other formats, try to make sense of it
	if len(cleaned) >= 10 && !strings.HasPrefix(cleaned, "+") {
		return "+" + cleaned
	}
	
	return ""
}

func sendContact(bot *tgbotapi.BotAPI, chatID int64, phoneNumber string) {
	processingMsg := tgbotapi.NewMessage(chatID, 
		fmt.Sprintf("📞 Kontakt tayyorlanmoqda: %s", phoneNumber))
	
	if _, err := bot.Send(processingMsg); err != nil {
		log.Printf("Error sending processing message: %v", err)
	}
	
	contact := tgbotapi.NewContact(chatID, phoneNumber, "User")
	
	if _, err := bot.Send(contact); err != nil {
		log.Printf("Error sending contact: %v", err)
		
		errorMsg := tgbotapi.NewMessage(chatID, 
			"❌ Kontakt yuborishda xatolik yuz berdi.\n"+
			"Iltimos, telefon raqamini tekshirib qaytadan yuboring.")
		
		if _, err := bot.Send(errorMsg); err != nil {
			log.Printf("Error sending error message: %v", err)
		}
		return
	}
	
	successMsg := tgbotapi.NewMessage(chatID, 
		"✅ Kontakt muvaffaqiyatli yuborildi!\n\n"+
		"📝 Eslatma: Telegram API xavfsizlik sababli telefon raqami orqali "+
		"to'g'ridan-to'g'ri username olishga ruxsat bermaydi. "+
		"Lekin siz kontaktni saqlashingiz va Telegram'da qidirishingiz mumkin.")
	
	if _, err := bot.Send(successMsg); err != nil {
		log.Printf("Error sending success message: %v", err)
	}
}