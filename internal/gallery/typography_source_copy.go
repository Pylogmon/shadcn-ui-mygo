package gallery

// The article text comes from the MIT-licensed shadcn Typography examples.
// See docs/upstream.json for the pinned revision and source digests.
type typographyArticleWords struct {
	title, lead, plan, beforeLink, link, afterLink, quote   string
	tax, subjects                                           string
	levels                                                  [3]string
	silence, revolt, sneaking, discovery, rebellion, uplift string
	headers                                                 [2]string
	rows                                                    [3][2]string
	resolution, moral                                       string
}

var typographyWordsByLanguage = map[string]typographyArticleWords{
	"en": {
		title:      "Taxing Laughter: The Joke Tax Chronicles",
		lead:       "Once upon a time, in a far-off land, there was a very lazy king who spent all day lounging on his throne. One day, his advisors came to him with a problem: the kingdom was running out of money.",
		plan:       "The King's Plan",
		beforeLink: "The king thought long and hard, and finally came up with",
		link:       "a brilliant plan",
		afterLink:  ": he would tax the jokes in the kingdom.",
		quote:      "\"After all,\" he said, \"everyone enjoys a good joke, so it's only fair that they should pay for the privilege.\"",
		tax:        "The Joke Tax",
		subjects:   "The king's subjects were not amused. They grumbled and complained, but the king was firm:",
		silence:    "As a result, people stopped telling jokes, and the kingdom fell into a gloom. But there was one person who refused to let the king's foolishness get him down: a court jester named Jokester.",
		revolt:     "Jokester's Revolt",
		sneaking:   "Jokester began sneaking into the castle in the middle of the night and leaving jokes all over the place: under the king's pillow, in his soup, even in the royal toilet. The king was furious, but he couldn't seem to stop Jokester.",
		discovery:  "And then, one day, the people of the kingdom discovered that the jokes left by Jokester were so funny that they couldn't help but laugh. And once they started laughing, they couldn't stop.",
		rebellion:  "The People's Rebellion",
		uplift:     "The people of the kingdom, feeling uplifted by the laughter, started to tell jokes and puns again, and soon the entire kingdom was in on the joke.",
		resolution: "The king, seeing how much happier his subjects were, realized the error of his ways and repealed the joke tax. Jokester was declared a hero, and the kingdom lived happily ever after.",
		moral:      "The moral of the story is: never underestimate the power of a good laugh and always be careful of bad ideas.",
		levels:     [3]string{"1st level of puns: 5 gold coins", "2nd level of jokes: 10 gold coins", "3rd level of one-liners: 20 gold coins"},
		headers:    [2]string{"King's Treasury", "People's happiness"},
		rows: [3][2]string{
			{"Empty", "Overflowing"},
			{"Modest", "Satisfied"},
			{"Full", "Ecstatic"},
		},
	},
	"ar": {
		title:      "فرض الضرائب على الضحك: سجلات ضريبة النكتة",
		lead:       "في قديم الزمان، في أرض بعيدة، كان هناك ملك كسول جداً يقضي يومه كله مستلقياً على عرشه. في أحد الأيام، جاءه مستشاروه بمشكلة: المملكة كانت تنفد من المال.",
		plan:       "خطة الملك",
		beforeLink: "فكر الملك طويلاً وبجد، وأخيراً توصل إلى",
		link:       "خطة عبقرية",
		afterLink:  ": سيفرض ضريبة على النكات في المملكة.",
		quote:      "\"في النهاية،\" قال، \"الجميع يستمتع بنكتة جيدة، لذا من العدل أن يدفعوا مقابل هذا الامتياز.\"",
		tax:        "ضريبة النكتة",
		subjects:   "لم يكن رعايا الملك سعداء. تذمروا واشتكوا، لكن الملك كان حازماً:",
		silence:    "نتيجة لذلك، توقف الناس عن رواية النكات، وغرقت المملكة في الكآبة. لكن كان هناك شخص واحد رفض أن تحبطه حماقة الملك: مهرج البلاط المسمى المازح.",
		revolt:     "ثورة المازح",
		sneaking:   "بدأ المازح يتسلل إلى القلعة في منتصف الليل ويترك النكات في كل مكان: تحت وسادة الملك، في حسائه، حتى في المرحاض الملكي. كان الملك غاضباً، لكنه لم يستطع إيقاف المازح.",
		discovery:  "وبعد ذلك، في يوم من الأيام، اكتشف سكان المملكة أن النكات التي تركها المازح كانت مضحكة جداً لدرجة أنهم لم يستطيعوا منع أنفسهم من الضحك. وبمجرد أن بدأوا بالضحك، لم يستطيعوا التوقف.",
		rebellion:  "ثورة الشعب",
		uplift:     "شعر سكان المملكة بالبهجة من الضحك، وبدأوا في رواية النكات والتورية مرة أخرى، وسرعان ما أصبحت المملكة بأكملها جزءاً من النكتة.",
		resolution: "الملك، عندما رأى مدى سعادة رعاياه، أدرك خطأ طرقه وألغى ضريبة النكتة. أُعلن المازح بطلاً، وعاشت المملكة في سعادة دائمة.",
		moral:      "مغزى القصة هو: لا تستهن أبداً بقوة الضحك الجيد وكن دائماً حذراً من الأفكار السيئة.",
		levels:     [3]string{"المستوى الأول من التورية: 5 قطع ذهبية", "المستوى الثاني من النكات: 10 قطع ذهبية", "المستوى الثالث من النكات القصيرة: 20 قطعة ذهبية"},
		headers:    [2]string{"خزينة الملك", "سعادة الشعب"},
		rows: [3][2]string{
			{"فارغة", "فائضة"},
			{"متواضعة", "راضٍ"},
			{"ممتلئة", "منتشٍ"},
		},
	},
	"he": {
		title:      "מיסוי הצחוק: כרוניקות מס הבדיחה",
		lead:       "היה היה פעם, בארץ רחוקה, מלך עצלן מאוד שבילה את כל היום בהתרווחות על כס מלכותו. יום אחד, יועציו באו אליו עם בעיה: הממלכה נגמר לה הכסף.",
		plan:       "התוכנית של המלך",
		beforeLink: "המלך חשב ארוכות וקשות, ולבסוף העלה",
		link:       "תוכנית גאונית",
		afterLink:  ": הוא ימסה את הבדיחות בממלכה.",
		quote:      "\"אחרי הכל,\" אמר, \"כולם נהנים מבדיחה טובה, אז זה רק הוגן שישלמו על הזכות הזו.\"",
		tax:        "מס הבדיחה",
		subjects:   "נתיני המלך לא היו מרוצים. הם התלוננו והתרעמו, אבל המלך היה נחוש:",
		silence:    "כתוצאה מכך, אנשים הפסיקו לספר בדיחות, והממלכה שקעה בעצב. אבל היה אדם אחד שסירב לתת לטיפשות המלך להפיל אותו: ליצן חצר בשם הבדחן.",
		revolt:     "המרד של הבדחן",
		sneaking:   "הבדחן התחיל להתגנב לטירה באמצע הלילה ולהשאיר בדיחות בכל מקום: מתחת לכרית המלך, במרק שלו, אפילו בשירותים המלכותיים. המלך היה זועם, אבל הוא לא הצליח לעצור את הבדחן.",
		discovery:  "ואז, יום אחד, תושבי הממלכה גילו שהבדיחות שהבדחן השאיר היו כל כך מצחיקות שהם לא יכלו להתאפק מלצחוק. וברגע שהתחילו לצחוק, הם לא יכלו להפסיק.",
		rebellion:  "המרד של העם",
		uplift:     "תושבי הממלכה, שהרגישו מרוממים מהצחוק, התחילו לספר בדיחות ומשחקי מילים שוב, ובקרוב כל הממלכה הייתה חלק מהבדיחה.",
		resolution: "המלך, כשראה כמה מאושרים נתיניו, הבין את טעותו וביטל את מס הבדיחה. הבדחן הוכרז כגיבור, והממלכה חיה באושר לנצח.",
		moral:      "המוסר של הסיפור הוא: לעולם אל תזלזל בכוח של צחוק טוב ותמיד היזהר מרעיונות רעים.",
		levels:     [3]string{"רמה ראשונה של משחקי מילים: 5 מטבעות זהב", "רמה שנייה של בדיחות: 10 מטבעות זהב", "רמה שלישית של חידודים: 20 מטבעות זהב"},
		headers:    [2]string{"אוצר המלך", "אושר העם"},
		rows: [3][2]string{
			{"ריק", "גדוש"},
			{"צנוע", "מרוצה"},
			{"מלא", "אקסטטי"},
		},
	},
}
