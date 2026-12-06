package main

// Made-up people and texts for the development backend (mock.go). Nothing here is a real person, number or
// message. Names and numbers are invented; phone numbers use the 555-01xx range reserved for fiction.

var mockFirst = []string{"Maya", "Theo", "Priya", "Jonas", "Lena", "Omar", "Ines", "Kofi", "Anya", "Mateo", "Sana", "Felix",
	"Noor", "Ravi", "Elsa", "Dmitri", "Chloe", "Tariq", "Greta", "Luca", "Amara", "Hugo", "Yara", "Ivan", "Nora", "Ezra",
	"Mila", "Sven", "Zoe", "Arjun", "Freya", "Bruno", "Leila", "Otto", "Tess", "Kian", "Ruth", "Milo", "Dara", "Pablo"}

var mockLast = []string{"Okafor", "Lindqvist", "Banerjee", "Moreau", "Haddad", "Novak", "Castillo", "Adeyemi", "Fischer",
	"Takahashi", "Petrov", "Mbeki", "Larsen", "Quinn", "Rossi", "Oyelaran", "Weiss", "Santos", "Kowalski", "Bishop"}

// Names in other scripts, to check shaping, alignment and initials.
var mockOther = []string{"田中 さくら", "王 伟", "محمد العلي", "דנה כהן", "Анна Волкова", "김 민준", "Σοφία Ν.", "नेहा शर्मा"}

var mockColors = []string{"#e8590c", "#2f9e44", "#7048e8", "#1971c2", "#c2255c", "#0c8599", "#e67700", "#5f3dc4", "#099268", "#d6336c"}

var mockShort = []string{
	"Sounds good", "On my way", "Can you call me?", "Running 10 min late", "Thanks!", "Haha yes", "See you at 7",
	"Did you see this?", "Perfect", "I'll check and get back to you", "No worries at all", "Ok", "Happy birthday!!",
	"Lunch tomorrow?", "Just landed", "Which one do you prefer?", "Let me think about it", "That works for me",
	"Almost there", "Miss you", "Look at this", "Done", "Can't wait", "Good morning", "Night!",
}

var mockLong = []string{
	"I was thinking about what you said last week, and I think you're right. We should probably book the tickets before the prices go up again, otherwise we'll end up paying twice as much for the same flight.",
	"Quick update: the plumber came this morning, fixed the leak under the sink and says the old pipe behind the wall needs replacing too, but that can wait until after the holidays. He'll send the quote by email.",
	"Reminder that the recital starts at 6:30, not 7. Doors open at 6. Parking is easiest behind the library, and there's no need to bring anything, they're providing programs. Dress is casual.",
}

var mockRTL = []string{
	"مرحبا! كيف حالك اليوم؟", "هل ما زلنا على موعدنا غدا؟", "شكرا جزيلا لك 🙏", "وصلت إلى المطار قبل قليل",
	"أرسل لي العنوان من فضلك", "تمام، نتقابل في الساعة الثامنة", "ههههه فعلا",
}
var mockHebrew = []string{"שלום! מה שלומך?", "נתראה מחר בשמונה", "תודה רבה!", "אני בדרך", "הגעתי, אפשר להיכנס?"}
var mockCJK = []string{
	"こんにちは!今日の夜は空いてる?", "ありがとう、すごく助かりました", "明日の10時に駅で待ってるね", "了解です!",
	"你好,周末有空吗?", "好的,我到了", "谢谢你!下次我请客", "나중에 전화할게요", "오늘 정말 즐거웠어요 😊",
}
var mockMixed = []string{
	"Meeting at 3 مع الفريق في القاعة B", "The word for hello is שלום (shalom) and 你好 (nǐ hǎo)", "Order #4471 ready — 受取可能です",
}
var mockEmojiOnly = []string{"😂", "❤️", "👍", "🎉🎉", "😭😭😭", "🙏", "🔥", "😍😍", "🤔", "👏👏👏", "🥳", "😅"}
var mockReactionEmoji = []string{"❤️", "👍", "😂", "😮", "😢", "🙏", "🔥"}
var mockLinks = []string{"https://example.com/trip-plan", "example.org/recipes/lentil-soup", "https://example.net/articles/2026/long-title-about-nothing"}

var mockGroupNames = []string{"Weekend crew", "Book club", "Family", "Flat 4B", "Hike planning", "Office lunch", "Choir", "Five-a-side",
	"Wedding logistics", "Road trip", "Neighbours", "Game night"}

var mockCodes = []string{
	"Your verification code is 482913. Don't share it with anyone.",
	"Your parcel is out for delivery today between 2 and 4 pm. Track it: https://example.com/track/ZX81",
	"Reminder: appointment tomorrow at 9:30. Reply C to confirm or R to reschedule.",
	"Account alert: a payment of 24.50 was made at Example Cafe. If this wasn't you, call the number on your card.",
}
