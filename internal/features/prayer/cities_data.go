package prayer

import "strings"

func bd(slug, bn, en string, lat, lon float64) City {
	return City{ID: "bd-" + slug, NameBn: bn, NameEn: en, CountryBn: "বাংলাদেশ", Lat: lat, Lon: lon, Timezone: "Asia/Dhaka"}
}

func world(slug, bn, en, countryBn string, lat, lon float64, tz string) City {
	return City{ID: "world-" + slug, NameBn: bn, NameEn: en, CountryBn: countryBn, Lat: lat, Lon: lon, Timezone: tz}
}

// cities holds 64 Bangladesh district headquarters followed by 28 major world cities.
var cities = []City{
	bd("dhaka", "ঢাকা", "Dhaka", 23.8103, 90.4125),
	bd("faridpur", "ফরিদপুর", "Faridpur", 23.6070, 89.8429),
	bd("gazipur", "গাজীপুর", "Gazipur", 23.9999, 90.4203),
	bd("gopalganj", "গোপালগঞ্জ", "Gopalganj", 23.0050, 89.8266),
	bd("kishoreganj", "কিশোরগঞ্জ", "Kishoreganj", 24.4449, 90.7766),
	bd("madaripur", "মাদারীপুর", "Madaripur", 23.1640, 90.1897),
	bd("manikganj", "মানিকগঞ্জ", "Manikganj", 23.8617, 90.0003),
	bd("munshiganj", "মুন্সিগঞ্জ", "Munshiganj", 23.5422, 90.5305),
	bd("narayanganj", "নারায়ণগঞ্জ", "Narayanganj", 23.6238, 90.5000),
	bd("narsingdi", "নরসিংদী", "Narsingdi", 23.9322, 90.7151),
	bd("rajbari", "রাজবাড়ী", "Rajbari", 23.7574, 89.6445),
	bd("shariatpur", "শরীয়তপুর", "Shariatpur", 23.2423, 90.4348),
	bd("tangail", "টাঙ্গাইল", "Tangail", 24.2513, 89.9167),
	bd("bandarban", "বান্দরবান", "Bandarban", 22.1953, 92.2184),
	bd("brahmanbaria", "ব্রাহ্মণবাড়িয়া", "Brahmanbaria", 23.9571, 91.1119),
	bd("chandpur", "চাঁদপুর", "Chandpur", 23.2333, 90.6712),
	bd("chattogram", "চট্টগ্রাম", "Chattogram", 22.3569, 91.7832),
	bd("cumilla", "কুমিল্লা", "Cumilla", 23.4607, 91.1809),
	bd("coxsbazar", "কক্সবাজার", "Cox's Bazar", 21.4272, 92.0058),
	bd("feni", "ফেনী", "Feni", 23.0159, 91.3976),
	bd("khagrachhari", "খাগড়াছড়ি", "Khagrachhari", 23.1193, 91.9847),
	bd("lakshmipur", "লক্ষ্মীপুর", "Lakshmipur", 22.9447, 90.8282),
	bd("noakhali", "নোয়াখালী", "Noakhali", 22.8696, 91.0994),
	bd("rangamati", "রাঙ্গামাটি", "Rangamati", 22.6533, 92.1735),
	bd("bogura", "বগুড়া", "Bogura", 24.8465, 89.3773),
	bd("chapainawabganj", "চাঁপাইনবাবগঞ্জ", "Chapainawabganj", 24.5965, 88.2775),
	bd("joypurhat", "জয়পুরহাট", "Joypurhat", 25.0947, 89.0225),
	bd("naogaon", "নওগাঁ", "Naogaon", 24.7936, 88.9318),
	bd("natore", "নাটোর", "Natore", 24.4206, 89.0003),
	bd("pabna", "পাবনা", "Pabna", 24.0064, 89.2372),
	bd("rajshahi", "রাজশাহী", "Rajshahi", 24.3745, 88.6042),
	bd("sirajganj", "সিরাজগঞ্জ", "Sirajganj", 24.4534, 89.7007),
	bd("bagerhat", "বাগেরহাট", "Bagerhat", 22.6516, 89.7859),
	bd("chuadanga", "চুয়াডাঙ্গা", "Chuadanga", 23.6402, 88.8418),
	bd("jashore", "যশোর", "Jashore", 23.1664, 89.2081),
	bd("jhenaidah", "ঝিনাইদহ", "Jhenaidah", 23.5448, 89.1539),
	bd("khulna", "খুলনা", "Khulna", 22.8456, 89.5403),
	bd("kushtia", "কুষ্টিয়া", "Kushtia", 23.9013, 89.1205),
	bd("magura", "মাগুরা", "Magura", 23.4855, 89.4198),
	bd("meherpur", "মেহেরপুর", "Meherpur", 23.7622, 88.6318),
	bd("narail", "নড়াইল", "Narail", 23.1725, 89.5127),
	bd("satkhira", "সাতক্ষীরা", "Satkhira", 22.7185, 89.0705),
	bd("barguna", "বরগুনা", "Barguna", 22.1596, 90.1265),
	bd("barishal", "বরিশাল", "Barishal", 22.7010, 90.3535),
	bd("bhola", "ভোলা", "Bhola", 22.6859, 90.6482),
	bd("jhalokati", "ঝালকাঠি", "Jhalokati", 22.6406, 90.1987),
	bd("patuakhali", "পটুয়াখালী", "Patuakhali", 22.3596, 90.3299),
	bd("pirojpur", "পিরোজপুর", "Pirojpur", 22.5841, 89.9720),
	bd("habiganj", "হবিগঞ্জ", "Habiganj", 24.3745, 91.4156),
	bd("moulvibazar", "মৌলভীবাজার", "Moulvibazar", 24.4829, 91.7774),
	bd("sunamganj", "সুনামগঞ্জ", "Sunamganj", 25.0658, 91.3950),
	bd("sylhet", "সিলেট", "Sylhet", 24.8949, 91.8687),
	bd("dinajpur", "দিনাজপুর", "Dinajpur", 25.6217, 88.6355),
	bd("gaibandha", "গাইবান্ধা", "Gaibandha", 25.3288, 89.5285),
	bd("kurigram", "কুড়িগ্রাম", "Kurigram", 25.8072, 89.6295),
	bd("lalmonirhat", "লালমনিরহাট", "Lalmonirhat", 25.9923, 89.2847),
	bd("nilphamari", "নীলফামারী", "Nilphamari", 25.9317, 88.8560),
	bd("panchagarh", "পঞ্চগড়", "Panchagarh", 26.3411, 88.5542),
	bd("rangpur", "রংপুর", "Rangpur", 25.7439, 89.2752),
	bd("thakurgaon", "ঠাকুরগাঁও", "Thakurgaon", 26.0337, 88.4616),
	bd("jamalpur", "জামালপুর", "Jamalpur", 24.9375, 89.9372),
	bd("mymensingh", "ময়মনসিংহ", "Mymensingh", 24.7471, 90.4203),
	bd("netrokona", "নেত্রকোণা", "Netrokona", 24.8103, 90.7279),
	bd("sherpur", "শেরপুর", "Sherpur", 25.0205, 90.0153),

	world("makkah", "মক্কা", "Makkah", "সৌদি আরব", 21.4225, 39.8262, "Asia/Riyadh"),
	world("madinah", "মদিনা", "Madinah", "সৌদি আরব", 24.4686, 39.6142, "Asia/Riyadh"),
	world("riyadh", "রিয়াদ", "Riyadh", "সৌদি আরব", 24.7136, 46.6753, "Asia/Riyadh"),
	world("jeddah", "জেদ্দা", "Jeddah", "সৌদি আরব", 21.4858, 39.1925, "Asia/Riyadh"),
	world("dubai", "দুবাই", "Dubai", "সংযুক্ত আরব আমিরাত", 25.2048, 55.2708, "Asia/Dubai"),
	world("doha", "দোহা", "Doha", "কাতার", 25.2854, 51.5310, "Asia/Qatar"),
	world("kuwait", "কুয়েত সিটি", "Kuwait City", "কুয়েত", 29.3759, 47.9774, "Asia/Kuwait"),
	world("muscat", "মাস্কাট", "Muscat", "ওমান", 23.5880, 58.3829, "Asia/Muscat"),
	world("manama", "মানামা", "Manama", "বাহরাইন", 26.2285, 50.5860, "Asia/Bahrain"),
	world("karachi", "করাচি", "Karachi", "পাকিস্তান", 24.8607, 67.0011, "Asia/Karachi"),
	world("lahore", "লাহোর", "Lahore", "পাকিস্তান", 31.5204, 74.3587, "Asia/Karachi"),
	world("islamabad", "ইসলামাবাদ", "Islamabad", "পাকিস্তান", 33.6844, 73.0479, "Asia/Karachi"),
	world("delhi", "দিল্লি", "Delhi", "ভারত", 28.6139, 77.2090, "Asia/Kolkata"),
	world("mumbai", "মুম্বাই", "Mumbai", "ভারত", 19.0760, 72.8777, "Asia/Kolkata"),
	world("kolkata", "কলকাতা", "Kolkata", "ভারত", 22.5726, 88.3639, "Asia/Kolkata"),
	world("chennai", "চেন্নাই", "Chennai", "ভারত", 13.0827, 80.2707, "Asia/Kolkata"),
	world("kualalumpur", "কুয়ালালামপুর", "Kuala Lumpur", "মালয়েশিয়া", 3.1390, 101.6869, "Asia/Kuala_Lumpur"),
	world("jakarta", "জাকার্তা", "Jakarta", "ইন্দোনেশিয়া", -6.2088, 106.8456, "Asia/Jakarta"),
	world("singapore", "সিঙ্গাপুর", "Singapore", "সিঙ্গাপুর", 1.3521, 103.8198, "Asia/Singapore"),
	world("bangkok", "ব্যাংকক", "Bangkok", "থাইল্যান্ড", 13.7563, 100.5018, "Asia/Bangkok"),
	world("istanbul", "ইস্তাম্বুল", "Istanbul", "তুরস্ক", 41.0082, 28.9784, "Europe/Istanbul"),
	world("cairo", "কায়রো", "Cairo", "মিশর", 30.0444, 31.2357, "Africa/Cairo"),
	world("london", "লন্ডন", "London", "যুক্তরাজ্য", 51.5074, -0.1278, "Europe/London"),
	world("paris", "প্যারিস", "Paris", "ফ্রান্স", 48.8566, 2.3522, "Europe/Paris"),
	world("berlin", "বার্লিন", "Berlin", "জার্মানি", 52.5200, 13.4050, "Europe/Berlin"),
	world("newyork", "নিউ ইয়র্ক", "New York", "যুক্তরাষ্ট্র", 40.7128, -74.0060, "America/New_York"),
	world("toronto", "টরন্টো", "Toronto", "কানাডা", 43.6532, -79.3832, "America/Toronto"),
	world("sydney", "সিডনি", "Sydney", "অস্ট্রেলিয়া", -33.8688, 151.2093, "Australia/Sydney"),
}

// ListCities returns cities matching query (Bangla or English, case-insensitive).
func ListCities(query string) []City {
	q := strings.ToLower(strings.TrimSpace(query))
	out := make([]City, 0, len(cities))
	for _, c := range cities {
		if q == "" || strings.Contains(strings.ToLower(c.NameBn), q) ||
			strings.Contains(strings.ToLower(c.NameEn), q) ||
			strings.Contains(strings.ToLower(c.CountryBn), q) || c.ID == q {
			out = append(out, c)
		}
	}
	return out
}

// CityByID finds a city by its id.
func CityByID(id string) (City, bool) {
	for _, c := range cities {
		if c.ID == id {
			return c, true
		}
	}
	return City{}, false
}
