package display

// Keys correspond to https://premium.masjidboardlive.com/v2/images/posters/en/<key>.jpg.
// The two Jumuah checklist cards share one source. Hajj 6 and 10 repeat Hajj 3.
// Narrations are condensed for the small display, with the provider's references.
type Reminder struct {
	Kind      string `json:"kind"`
	Title     string `json:"title"`
	Arabic    string `json:"arabic,omitempty"`
	Body      string `json:"body"`
	Reference string `json:"reference,omitempty"`
}

var reminderCards = map[string]Reminder{
	"thursDuroodPoster":     {"Hadith", "Durood on Jumuah", "", "For reciting Durood 100 times between Thursday after Maghrib and Friday, Allah fulfils 30 needs in this world and 70 in the Akhirah.", "Baihaqi"},
	"jumuahSunnah/1":        {"Sunnah", "Sunan of Jumuah · 1 of 2", "", "• Recite Durood Shareef [Ibn Majah]\n• Recite Surah Al-Kahf [Muslim]\n• Clip the nails and remove unwanted hair [Fat-hul Bari]\n• Perform Ghusl [Bukhari]\n• Apply perfume and oil the hair [Bukhari]", ""},
	"jumuahSunnah/2":        {"Sunnah", "Sunan of Jumuah · 2 of 2", "", "• Wear clean, beautiful clothes [Abu Dawud]\n• Go to the Masjid early [Tirmidhi]\n• Walk to the Masjid [Ibn Majah]\n• Sit close to the Imam [Tirmidhi]\n• Listen carefully to the Khutbah [Tirmidhi]", ""},
	"ayaamPoster":           {"Hadith", "Ayyaam Al-Beed", "", "Fasting three days each month is like fasting a lifetime. The White Days fall on the 13th, 14th and 15th of the Islamic month.", "Nasai"},
	"islamicMonthPoster":    {"Dua", "A new Islamic month", "اللَّهُمَّ أَدْخِلْهُ عَلَيْنَا بِالْأَمْنِ وَالْإِيمَانِ، وَالسَّلَامَةِ وَالْإِسْلَامِ، وَرِضْوَانٍ مِنَ الرَّحْمَٰنِ، وَجِوَارٍ مِنَ الشَّيْطَانِ", "O Allah! Bring it (this month or year) upon us with safety and faith, with peace and Islam, with the pleasure of Ar-Rahman (The Compassionate), and protection from the devil.", "Al-Mu’jamul Awsat [Tabrani]"},
	"muharramPoster1":       {"Hadith", "Fasting in Muharram", "", "The fast of Arafat on 9 Dhul Hijjah compensates for two years of sins. Each fast in Muharram brings the reward of thirty fasts.", "Al-Tabrani, Al-Targhib wa Al-Tarhib"},
	"muharramPoster2":       {"Hadith", "The fast of Ashura", "", "Muawiyah ibn Abi Sufyan relates that Rasulullah (SAW) fasted on Ashura and left others free to choose. The accompanying reminder suggests fasting on 9 and 10 or 10 and 11 Muharram.", "Bukhari"},
	"muharramPoster3":       {"Hadith", "Ashura", "", "Abu Qatadah relates that Rasulullah (SAW) described the fast of Ashura as expiation for the previous year’s minor sins.", "Bukhari"},
	"ashuraSpendPoster":     {"Hadith", "Generosity on Ashura", "", "Abu Hurayrah relates that Allah increases provision throughout the year for those who spend generously on their families on Ashura.", "Bayhaqi"},
	"rajabPoster":           {"Dua", "Rajab and Sha’baan", "اللَّهُمَّ بَارِكْ لَنَا فِي رَجَبٍ وَشَعْبَانَ وَبَلِّغْنَا رَمَضَانَ", "O Allah! Grant us Barakah (blessing) during the month of Rajab and Sha’ban, and allow us to reach Ramadan.", "Shu’abul-Iman 3534 · Ibn Sunni 660"},
	"ramadanApproachPoster": {"Dua", "As Ramadan approaches", "اللَّهُمَّ سَلِّمْنِي لِرَمَضَانَ، وَسَلِّمْ رَمَضَانَ لِي، وَتَسَلَّمْهُ مِنِّي مُتَقَبَّلًا", "O Allah! Preserve me for Ramadan, safeguard Ramadhan for me, and accept it from me.", "Ad-Dua of Tabrani · 912"},
	"ramadanPoster1":        {"Dua", "Ramadan · Mercy", "رَبِّ اغْفِرْ وَارْحَمْ وَأَنْتَ خَيْرُ الرَّاحِمِينَ", "O my Rabb, Forgive and have Mercy, and You are the best of those who have Mercy.", ""},
	"ramadanPoster2":        {"Dua", "Ramadan · Forgiveness", "أَسْتَغْفِرُ اللَّهَ رَبِّي مِنْ كُلِّ ذَنْبٍ وَأَتُوبُ إِلَيْهِ", "I seek forgiveness from Allah, my Rabb, from all my sins, and I return to him (through repentance).", ""},
	"ramadanPoster3":        {"Dua", "Protection from Jahannam", "اللَّهُمَّ أَجِرْنِي مِنَ النَّارِ", "O Allah! Save me from The Fire (Jahannam).", ""},
	"laylatulQadrPoster":    {"Dua", "Laylatul Qadr", "اللَّهُمَّ إِنَّكَ عَفُوٌّ تُحِبُّ الْعَفْوَ فَاعْفُ عَنِّي", "O Allah! You are The One Who Forgives, You love to forgive, so forgive me.", ""},
	"iftaarPoster":          {"Dua", "Breaking the fast", "اللَّهُمَّ لَكَ صُمْتُ وَعَلَى رِزْقِكَ أَفْطَرْتُ", "O Allah! I have fasted for you, and with your provision do I break my fast.", "Abu Dawud"},
	"eidDuaPoster":          {"Dua", "Eid greetings", "تَقَبَّلَ اللَّهُ مِنَّا وَمِنْكُمْ", "Jubayr ibn Nufayr relates that the companions of Rasulullah (SAW) greeted one another with these words on Eid.", "Fat-hul Bari"},
	"hajjPoster1":           {"Hadith", "Days of Dhul Hijjah", "", "Worship is especially beloved to Allah in the first ten days. The narration likens a day’s fast, excluding the tenth, to a year’s fasting and worship at night to that of Laylatul Qadr.", "Tirmidhi"},
	"hajjPoster2":           {"Hadith", "Preparing for Qurbani", "", "When the moon of Dhul Hijjah is sighted, those intending to offer a sacrifice should leave their hair and nails untouched.", "Muslim"},
	"hajjPoster3":           {"Dhikr", "Dhikr in Dhul Hijjah", "سُبْحَانَ اللَّهِ، الْحَمْدُ لِلَّهِ، لَا إِلَٰهَ إِلَّا اللَّهُ، اللَّهُ أَكْبَرُ", "Increase Tasbeeh, Tahmeed, Takbeer and Tahleel during the first ten days of Dhul Hijjah.", "At-Targheeb wa At-Tarheeb"},
	"hajjPoster4":           {"Hadith", "Good deeds in Dhul Hijjah", "", "Rasulullah (SAW) taught that good deeds performed during the first ten days of Dhul Hijjah have an exceptional reward unmatched on other days.", "Bukhari"},
	"hajjPoster5":           {"Sunnah", "Four practices", "", "Hafsah relates four practices of Rasulullah (SAW)\n• Fasting on Ashura\n• Fasting during the first nine days of Dhul Hijjah\n• Fasting three days each month\n• Two Rak’at Sunnah before Fajr Fard", "Nasai"},
	"hajjPoster7":           {"Hadith", "Five nights of worship", "", "The narration links worship on five nights with entry to Jannah. These are the nights of 8, 9 and 10 Dhul Hijjah, Eid-ul-Fitr and 15 Sha’baan.", "At-Targheeb wa At-Tarheeb"},
	"hajjPoster8":           {"Hadith", "The fast of Arafah", "", "When asked about fasting on 9 Dhul Hijjah, Rasulullah (SAW) explained that it expiates the minor sins of the current and preceding year.", "Ibn Hibban"},
	"hajjPoster9":           {"Hadith", "Qurbani", "", "The sacrifice is especially dear to Allah during the days of Qurbani. Allah accepts it before the blood reaches the ground. Offer it with a heart happy to fulfil His command.", "Tirmidhi"},
	"tashreeqPoster":        {"Dhikr", "Takbeer-e-Tashreeq", "اللَّهُ أَكْبَرُ اللَّهُ أَكْبَرُ، لَا إِلَٰهَ إِلَّا اللَّهُ وَاللَّهُ أَكْبَرُ، اللَّهُ أَكْبَرُ وَلِلَّهِ الْحَمْدُ", "Recite after every Fard salaah from Fajr on 9 Dhul Hijjah through Asr on 13 Dhul Hijjah.", "Kitābul Āthār"},
}
