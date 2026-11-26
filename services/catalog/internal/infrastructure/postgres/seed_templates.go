package postgres

// demoTemplates — шаблоны демонстрационного каталога.
// Каждый шаблон детерминированно разворачивается в товары: бренд × размер
// упаковки. Ассортимент намеренно разнороден по ценам и объёмам, чтобы
// алгоритму оптимизации было из чего подбирать сопоставимые замены
// (≈580 товаров на магазин).
var demoTemplates = []tmpl{
	// --- Молочные продукты (milk) -----------------------------------------
	{categoryID: "moloko", purpose: "milk", base: "Молоко 3.2%", brands: []string{"Домик в деревне", "Молочные реки"},
		sizes: []sizeSpec{{500, "ml", 4590}, {900, "ml", 7490}, {1000, "ml", 7990}}},
	{categoryID: "moloko", purpose: "milk", base: "Молоко 2.5%", brands: []string{"Простоквашино", "Соболева"},
		sizes: []sizeSpec{{500, "ml", 4290}, {930, "ml", 6990}, {950, "ml", 7290}}},
	{categoryID: "moloko", purpose: "milk", base: "Молоко сгущённое", brands: []string{"Ичалка", "Российское"},
		sizes: []sizeSpec{{380, "g", 7490}, {380, "g", 6990}, {500, "g", 8990}}},
	{categoryID: "moloko", purpose: "milk", base: "Сливки 20%", brands: []string{"Домик в деревне", "Валеевские"},
		sizes: []sizeSpec{{200, "ml", 5990}, {250, "ml", 6990}, {500, "ml", 11990}}},

	// --- Кисломолочные (yogurt) --------------------------------------------
	{categoryID: "kislo", purpose: "yogurt", base: "Кефир 2.5%", brands: []string{"Простоквашино", "Домик в деревне"},
		sizes: []sizeSpec{{400, "ml", 4990}, {900, "ml", 8490}, {950, "ml", 8990}}},
	{categoryID: "kislo", purpose: "yogurt", base: "Ряженка 4%", brands: []string{"Своя корова", "Крестьянское"},
		sizes: []sizeSpec{{400, "ml", 5290}, {900, "ml", 9290}, {930, "ml", 9490}}},
	{categoryID: "kislo", purpose: "yogurt", base: "Йогурт натуральный", brands: []string{"Биолакт", "Гааса Хютте"},
		sizes: []sizeSpec{{140, "g", 2990}, {240, "g", 4490}, {320, "g", 5790}}},
	{categoryID: "kislo", purpose: "yogurt", base: "Творог 9%", brands: []string{"Простоквашино", "Истринский"},
		sizes: []sizeSpec{{180, "g", 5490}, {220, "g", 6490}, {250, "g", 7190}}},
	{categoryID: "kislo", purpose: "yogurt", base: "Сметана 15%", brands: []string{"Домик в деревне", "Своя корова"},
		sizes: []sizeSpec{{300, "g", 5990}, {400, "g", 7490}, {500, "g", 8990}}},

	// --- Сыры и масла (cheese / butter) ------------------------------------
	{categoryID: "syry", purpose: "cheese", base: "Сыр Гауда", brands: []string{"Свитлогорье", "Пит-продукт"},
		sizes: []sizeSpec{{150, "g", 11990}, {200, "g", 15490}, {250, "g", 18990}}},
	{categoryID: "syry", purpose: "cheese", base: "Сыр Российский", brands: []string{"Ростагроэкспорт", "Ламбер"},
		sizes: []sizeSpec{{160, "g", 10990}, {220, "g", 14490}, {300, "g", 18990}}},
	{categoryID: "syry", purpose: "cheese", base: "Сыр творожный", brands: []string{"Сочинский", "Даниссимо"},
		sizes: []sizeSpec{{145, "g", 8990}, {200, "g", 11490}, {250, "g", 13990}}},
	{categoryID: "syry", purpose: "butter", base: "Масло сливочное 82.5%", brands: []string{"Крестьянское", "Эконива"},
		sizes: []sizeSpec{{100, "g", 7990}, {180, "g", 13490}, {200, "g", 14990}}},
	{categoryID: "syry", purpose: "butter", base: "Масло сливочное 72.5%", brands: []string{"Свитлогорье", "Домик в деревне"},
		sizes: []sizeSpec{{100, "g", 6490}, {180, "g", 11490}, {200, "g", 12490}}},
	{categoryID: "syry", purpose: "butter", base: "Маргарин", brands: []string{"Эконива", "Слобода"},
		sizes: []sizeSpec{{200, "g", 6990}, {250, "g", 8490}, {400, "g", 12990}}},

	// --- Яйца (other) -------------------------------------------------------
	{categoryID: "yaytsa", purpose: "other", base: "Яйца куриные С1, 10 шт", brands: []string{"Петелинка", "Краснокамское"},
		sizes: []sizeSpec{{540, "g", 7990}, {600, "g", 8990}, {720, "g", 10990}}},
	{categoryID: "yaytsa", purpose: "other", base: "Яйца куриные С0, 10 шт", brands: []string{"Петелинка", "Домик в деревне"},
		sizes: []sizeSpec{{540, "g", 8990}, {600, "g", 9990}, {720, "g", 11990}}},

	// --- Хлеб (bread) -------------------------------------------------------
	{categoryID: "hleb", purpose: "bread", base: "Хлеб бородинский", brands: []string{"Хлебный дом", "Каравай"},
		sizes: []sizeSpec{{300, "g", 3490}, {400, "g", 4590}, {500, "g", 5490}}},
	{categoryID: "hleb", purpose: "bread", base: "Хлеб белый", brands: []string{"Хлебный дом", "Торжокский"},
		sizes: []sizeSpec{{300, "g", 2690}, {400, "g", 3490}, {450, "g", 3890}}},
	{categoryID: "hleb", purpose: "bread", base: "Батон нарезной", brands: []string{"Каравай", "Торжокский"},
		sizes: []sizeSpec{{350, "g", 3290}, {400, "g", 3790}, {500, "g", 4590}}},
	{categoryID: "hleb", purpose: "bread", base: "Лаваш тонкий", brands: []string{"Хлебный дом", "Наш Лаваш"},
		sizes: []sizeSpec{{250, "g", 3290}, {350, "g", 4490}, {500, "g", 5990}}},
	{categoryID: "hleb", purpose: "bread", base: "Булочки с маком", brands: []string{"Каравай", "Хлебный дом"},
		sizes: []sizeSpec{{200, "g", 3990}, {300, "g", 5490}, {400, "g", 6990}}},

	// --- Мясо и птица (meat) ------------------------------------------------
	{categoryID: "myaso", purpose: "meat", base: "Филе куриное охлаждённое", brands: []string{"Петелинка", "Свиное"},
		sizes: []sizeSpec{{500, "g", 14990}, {700, "g", 20490}, {1000, "g", 27990}}},
	{categoryID: "myaso", purpose: "meat", base: "Голень куриная", brands: []string{"Петелинка", "Петелинка-ЛП"},
		sizes: []sizeSpec{{600, "g", 9990}, {900, "g", 14490}, {1000, "g", 15990}}},
	{categoryID: "myaso", purpose: "meat", base: "Фарш куриный", brands: []string{"Свиное", "Петелинка"},
		sizes: []sizeSpec{{400, "g", 11990}, {500, "g", 14490}, {800, "g", 21990}}},
	{categoryID: "myaso", purpose: "meat", base: "Стейк свиной", brands: []string{"Мираторг", "Свиное"},
		sizes: []sizeSpec{{400, "g", 19990}, {600, "g", 28990}, {800, "g", 37490}}},
	{categoryID: "myaso", purpose: "meat", base: "Говядина тушеная", brands: []string{"Мираторг", "Пава"},
		sizes: []sizeSpec{{400, "g", 32990}, {500, "g", 39990}, {800, "g", 61990}}},
	{categoryID: "myaso", purpose: "meat", base: "Котлеты домашние", brands: []string{"Свиное", "Петелинка"},
		sizes: []sizeSpec{{450, "g", 15990}, {600, "g", 20990}, {800, "g", 27490}}},

	// --- Колбасы (meat) -----------------------------------------------------
	{categoryID: "kolbasa", purpose: "meat", base: "Сосиски молочные", brands: []string{"Петелинка", "Останкино"},
		sizes: []sizeSpec{{350, "g", 10990}, {450, "g", 13490}, {600, "g", 17490}}},
	{categoryID: "kolbasa", purpose: "meat", base: "Колбаса Докторская", brands: []string{"Останкино", "Черкизово"},
		sizes: []sizeSpec{{350, "g", 13990}, {450, "g", 17490}, {500, "g", 19490}}},
	{categoryID: "kolbasa", purpose: "meat", base: "Сардельки", brands: []string{"Черкизово", "Петелинка"},
		sizes: []sizeSpec{{300, "g", 9990}, {400, "g", 12990}, {500, "g", 15990}}},

	// --- Рыба (fish) --------------------------------------------------------
	{categoryID: "ryba", purpose: "fish", base: "Филе минтая", brands: []string{"Рыбное место", "Океан"},
		sizes: []sizeSpec{{300, "g", 12990}, {450, "g", 18490}, {600, "g", 23990}}},
	{categoryID: "ryba", purpose: "fish", base: "Сельдь слабосолёная", brands: []string{"Рыбное место", "Балтфриш"},
		sizes: []sizeSpec{{250, "g", 11990}, {400, "g", 18490}, {500, "g", 22490}}},
	{categoryID: "ryba", purpose: "fish", base: "Креветки очищенные", brands: []string{"Океан", "Рыбное место"},
		sizes: []sizeSpec{{200, "g", 19990}, {250, "g", 24490}, {300, "g", 28990}}},
	{categoryID: "ryba", purpose: "fish", base: "Горбуша натуральная", brands: []string{"Океан", "Рыбное место"},
		sizes: []sizeSpec{{180, "g", 9990}, {240, "g", 12990}, {250, "g", 13490}}},

	// --- Консервы (canned) --------------------------------------------------
	{categoryID: "myaso-konservy", purpose: "canned", base: "Говядина тушёная", brands: []string{"Гурмания", "Пава"},
		sizes: []sizeSpec{{338, "g", 21990}, {480, "g", 29990}, {500, "g", 31490}}},
	{categoryID: "myaso-konservy", purpose: "canned", base: "Свинина тушёная", brands: []string{"Гурмания", "Момент"},
		sizes: []sizeSpec{{338, "g", 19990}, {480, "g", 27490}, {500, "g", 28990}}},
	{categoryID: "ryba-konservy", purpose: "canned", base: "Сайра в масле", brands: []string{"Океан", "Рыбное место"},
		sizes: []sizeSpec{{245, "g", 10990}, {300, "g", 13490}, {400, "g", 16990}}},
	{categoryID: "ryba-konservy", purpose: "canned", base: "Тунец в собственном соку", brands: []string{"Океан", "Rio Mare"},
		sizes: []sizeSpec{{160, "g", 14990}, {200, "g", 18490}, {240, "g", 21490}}},
	{categoryID: "ovoshchi-konservy", purpose: "canned", base: "Горошек зелёный", brands: []string{"Момент", "Сибирский сбор"},
		sizes: []sizeSpec{{180, "g", 4990}, {250, "g", 6490}, {400, "g", 9490}}},
	{categoryID: "ovoshchi-konservy", purpose: "canned", base: "Кукуруза сладкая", brands: []string{"Момент", "Сибирский сбор"},
		sizes: []sizeSpec{{180, "g", 5290}, {250, "g", 6790}, {400, "g", 9990}}},
	{categoryID: "ovoshchi-konservy", purpose: "canned", base: "Огурцы солёные", brands: []string{"Момент", "Бабушкин вкус"},
		sizes: []sizeSpec{{250, "g", 5490}, {300, "g", 6490}, {680, "g", 11990}}},

	// --- Овощи (vegetable) --------------------------------------------------
	{categoryID: "ovoshchi", purpose: "vegetable", base: "Картофель мытый", brands: []string{"Дачный урожай", "Овощи Сибири"},
		sizes: []sizeSpec{{1000, "g", 4990}, {1500, "g", 6990}, {2500, "g", 10990}}},
	{categoryID: "ovoshchi", purpose: "vegetable", base: "Огурцы гладкие", brands: []string{"Дачный урожай", "Агро-Альянс"},
		sizes: []sizeSpec{{400, "g", 6990}, {600, "g", 9990}, {800, "g", 12490}}},
	{categoryID: "ovoshchi", purpose: "vegetable", base: "Томаты розовые", brands: []string{"Агро-Альянс", "Овощи Сибири"},
		sizes: []sizeSpec{{400, "g", 8990}, {600, "g", 12990}, {800, "g", 15990}}},
	{categoryID: "ovoshchi", purpose: "vegetable", base: "Морковь столовая", brands: []string{"Дачный урожай", "Овощи Сибири"},
		sizes: []sizeSpec{{500, "g", 3490}, {800, "g", 5290}, {1000, "g", 6490}}},
	{categoryID: "ovoshchi", purpose: "vegetable", base: "Лук репчатый", brands: []string{"Дачный урожай", "Агро-Альянс"},
		sizes: []sizeSpec{{500, "g", 2990}, {1000, "g", 5490}, {2000, "g", 9990}}},
	{categoryID: "ovoshchi", purpose: "vegetable", base: "Капуста белокочанная", brands: []string{"Овощи Сибири", "Дачный урожай"},
		sizes: []sizeSpec{{700, "g", 3990}, {1200, "g", 6490}, {1500, "g", 7990}}},

	// --- Фрукты (fruit) -----------------------------------------------------
	{categoryID: "frukty", purpose: "fruit", base: "Яблоки Гренни", brands: []string{"Фрутко", "Сады Придонья"},
		sizes: []sizeSpec{{600, "g", 5990}, {1000, "g", 9490}, {1300, "g", 11990}}},
	{categoryID: "frukty", purpose: "fruit", base: "Бананы", brands: []string{"Фрутко", "Эквадор"},
		sizes: []sizeSpec{{600, "g", 6490}, {1000, "g", 10490}, {1200, "g", 12490}}},
	{categoryID: "frukty", purpose: "fruit", base: "Апельсины", brands: []string{"Фрутко", "Сады Придонья"},
		sizes: []sizeSpec{{500, "g", 7490}, {900, "g", 12990}, {1200, "g", 16990}}},
	{categoryID: "frukty", purpose: "fruit", base: "Бананы спелые", brands: []string{"Эквадор", "Фрутко"},
		sizes: []sizeSpec{{700, "g", 6990}, {1100, "g", 10990}, {1400, "g", 13490}}},

	// --- Крупы (grain) ------------------------------------------------------
	{categoryID: "krupy", purpose: "grain", base: "Гречка ядрица", brands: []string{"Мистраль", "Увелка"},
		sizes: []sizeSpec{{450, "g", 5490}, {800, "g", 8990}, {900, "g", 9990}}},
	{categoryID: "krupy", purpose: "grain", base: "Рис длиннозёрный", brands: []string{"Мистраль", "Кубань-Рис"},
		sizes: []sizeSpec{{450, "g", 5990}, {800, "g", 9990}, {1000, "g", 11990}}},
	{categoryID: "krupy", purpose: "grain", base: "овсяные хлопья", brands: []string{"Мистраль", "Геркулес"},
		sizes: []sizeSpec{{400, "g", 4990}, {700, "g", 7990}, {900, "g", 9490}}},
	{categoryID: "krupy", purpose: "grain", base: "Горох колотый", brands: []string{"Мистраль", "Увелка"},
		sizes: []sizeSpec{{400, "g", 3990}, {700, "g", 6490}, {800, "g", 7190}}},
	{categoryID: "krupy", purpose: "grain", base: "Пшено", brands: []string{"Увелка", "Мистраль"},
		sizes: []sizeSpec{{400, "g", 4490}, {700, "g", 7490}, {900, "g", 9490}}},

	// --- Макароны (pasta) ---------------------------------------------------
	{categoryID: "makarony", purpose: "pasta", base: "Макароны спагетти", brands: []string{"Мистраль", "Шебекинские"},
		sizes: []sizeSpec{{400, "g", 4490}, {450, "g", 4990}, {900, "g", 8990}}},
	{categoryID: "makarony", purpose: "pasta", base: "Макароны рожки", brands: []string{"Шебекинские", "Мистраль"},
		sizes: []sizeSpec{{400, "g", 4290}, {450, "g", 4790}, {800, "g", 7990}}},
	{categoryID: "makarony", purpose: "pasta", base: "Лапша яичная", brands: []string{"Мистраль", "Шебекинские"},
		sizes: []sizeSpec{{300, "g", 3990}, {400, "g", 4990}, {700, "g", 7990}}},

	// --- Мука и сахар (other) ------------------------------------------------
	{categoryID: "muka", purpose: "other", base: "Мука пшеничная в/с", brands: []string{"Макфа", "Злак-Альянс"},
		sizes: []sizeSpec{{1000, "g", 4990}, {2000, "g", 8990}, {2500, "g", 10990}}},
	{categoryID: "muka", purpose: "other", base: "Сахар-песок", brands: []string{"Русагро", "Своя корова"},
		sizes: []sizeSpec{{500, "g", 3990}, {1000, "g", 7490}, {1500, "g", 10490}}},
	{categoryID: "muka", purpose: "other", base: "Соль пищевая", brands: []string{"Русагро", "Одесса"},
		sizes: []sizeSpec{{500, "g", 1990}, {1000, "g", 3490}, {1500, "g", 4790}}},

	// --- Напитки (beverage) --------------------------------------------------
	{categoryID: "napitki", purpose: "beverage", base: "Кола", brands: []string{"Coca-Cola", "Rich"},
		sizes: []sizeSpec{{330, "ml", 6990}, {500, "ml", 9490}, {1000, "ml", 15990}}},
	{categoryID: "napitki", purpose: "beverage", base: "Лимонад", brands: []string{"Rich", "Добрый"},
		sizes: []sizeSpec{{500, "ml", 5990}, {1000, "ml", 9990}, {1500, "ml", 13490}}},
	{categoryID: "voda", purpose: "beverage", base: "Вода питьевая", brands: []string{"Святой источник", "Аква"},
		sizes: []sizeSpec{{500, "ml", 2490}, {1500, "ml", 4490}, {1900, "ml", 5490}}},
	{categoryID: "voda", purpose: "beverage", base: "Вода негазированная", brands: []string{"Аква", "Святой источник"},
		sizes: []sizeSpec{{600, "ml", 2990}, {1500, "ml", 4990}, {5000, "ml", 14990}}},
	{categoryID: "soki", purpose: "beverage", base: "Сок яблочный", brands: []string{"Добрый", "Любимый"},
		sizes: []sizeSpec{{500, "ml", 7990}, {900, "ml", 13490}, {1000, "ml", 14490}}},
	{categoryID: "soki", purpose: "beverage", base: "Сок томатный", brands: []string{"Любимый", "Добрый"},
		sizes: []sizeSpec{{500, "ml", 7490}, {900, "ml", 12990}, {1000, "ml", 13990}}},
	{categoryID: "soki", purpose: "beverage", base: "Морс клюквенный", brands: []string{"Добрый", "Любимый"},
		sizes: []sizeSpec{{500, "ml", 6990}, {950, "ml", 12490}, {1000, "ml", 12990}}},

	// --- Кофе и чай ---------------------------------------------------------
	{categoryID: "kofe", purpose: "coffee", base: "Кофе молотый", brands: []string{"Jardin", "Nescafe"},
		sizes: []sizeSpec{{100, "g", 15990}, {250, "g", 34900}, {450, "g", 57900}}},
	{categoryID: "kofe", purpose: "coffee", base: "Кофе в зёрнах", brands: []string{"Jardin", "Эфиопия"},
		sizes: []sizeSpec{{200, "g", 29990}, {400, "g", 55900}, {500, "g", 67900}}},
	{categoryID: "kofe", purpose: "coffee", base: "Кофе растворимый", brands: []string{"Nescafe", "Tchibo"},
		sizes: []sizeSpec{{50, "g", 14990}, {95, "g", 26990}, {190, "g", 49900}}},
	{categoryID: "chai", purpose: "tea", base: "Чай чёрный в пакетиках", brands: []string{"Ahmad", "Granny's"},
		sizes: []sizeSpec{{25, "pc", 8990}, {50, "pc", 15990}, {100, "pc", 27990}}},
	{categoryID: "chai", purpose: "tea", base: "Чай зелёный в пакетиках", brands: []string{"Granny's", "Ahmad"},
		sizes: []sizeSpec{{25, "pc", 9490}, {50, "pc", 16990}, {90, "pc", 27900}}},

	// --- Снеки (snack) --------------------------------------------------------
	{categoryID: "sneki", purpose: "snack", base: "Чипсы картофельные", brands: []string{"Lay's", "Чипсо"},
		sizes: []sizeSpec{{40, "g", 4490}, {70, "g", 6990}, {110, "g", 9990}}},
	{categoryID: "sneki", purpose: "snack", base: "Сухарики", brands: []string{"Чипсо", "Хрусteam"},
		sizes: []sizeSpec{{60, "g", 3990}, {100, "g", 5990}, {140, "g", 7490}}},
	{categoryID: "sneki", purpose: "snack", base: "Сушки", brands: []string{"Мономах", "Крекер"},
		sizes: []sizeSpec{{180, "g", 4490}, {250, "g", 5990}, {350, "g", 7990}}},
	{categoryID: "pechenye", purpose: "snack", base: "Печенье овсяное", brands: []string{"Юбилейное", "Мондэлис"},
		sizes: []sizeSpec{{200, "g", 5990}, {300, "g", 8490}, {400, "g", 10990}}},
	{categoryID: "pechenye", purpose: "snack", base: "Вафли", brands: []string{"Юбилейное", "Волжский пекарь"},
		sizes: []sizeSpec{{150, "g", 5490}, {250, "g", 8490}, {300, "g", 9990}}},
	{categoryID: "pechenye", purpose: "snack", base: "Пряники", brands: []string{"Мондэлис", "Юбилейное"},
		sizes: []sizeSpec{{180, "g", 4990}, {250, "g", 6790}, {350, "g", 9490}}},
	{categoryID: "sladosti", purpose: "sweets", base: "Шоколад молочный", brands: []string{"Бабаевский", "Мондэлис"},
		sizes: []sizeSpec{{80, "g", 7990}, {90, "g", 8990}, {100, "g", 9990}}},
	{categoryID: "sladosti", purpose: "sweets", base: "Шоколад тёмный", brands: []string{"Мондэлис", "Бабаевский"},
		sizes: []sizeSpec{{80, "g", 8490}, {90, "g", 9490}, {100, "g", 10490}}},
	{categoryID: "sladosti", purpose: "sweets", base: "Конфеты ассорти", brands: []string{"Бабаевский", "Красный Октябрь"},
		sizes: []sizeSpec{{200, "g", 14990}, {300, "g", 21490}, {500, "g", 33900}}},

	// --- Мороженое и заморозка ---------------------------------------------
	{categoryID: "morozhenoe", purpose: "frozen", base: "Пломбир ванильный", brands: []string{"Морозко", "Свободное"},
		sizes: []sizeSpec{{100, "g", 4990}, {450, "g", 17990}, {700, "g", 25990}}},
	{categoryID: "morozhenoe", purpose: "frozen", base: "Эскимо шоколадное", brands: []string{"Морозко", "Кремлевское"},
		sizes: []sizeSpec{{90, "g", 5490}, {360, "g", 19990}, {450, "g", 23990}}},
	{categoryID: "zamorozka", purpose: "frozen", base: "Пельмени домашние", brands: []string{"Свиное", "Минутка"},
		sizes: []sizeSpec{{450, "g", 13990}, {700, "g", 20490}, {800, "g", 22990}}},
	{categoryID: "zamorozka", purpose: "frozen", base: "Котлеты замороженные", brands: []string{"Минутка", "Свиное"},
		sizes: []sizeSpec{{300, "g", 9990}, {500, "g", 15990}, {700, "g", 21490}}},
	{categoryID: "zamorozka", purpose: "frozen", base: "Куриные крылья замороженные", brands: []string{"Петелинка", "Минутка"},
		sizes: []sizeSpec{{500, "g", 12990}, {750, "g", 18490}, {1000, "g", 23990}}},
	{categoryID: "ovoshchi-zamorozka", purpose: "vegetable", base: "Горошек замороженный", brands: []string{"Сибирский сбор", "Минутка"},
		sizes: []sizeSpec{{450, "g", 7990}, {700, "g", 11990}, {1000, "g", 15990}}},
	{categoryID: "ovoshchi-zamorozka", purpose: "vegetable", base: "Смесь овощная замороженная", brands: []string{"Минутка", "Сибирский сбор"},
		sizes: []sizeSpec{{400, "g", 8490}, {700, "g", 13490}, {1000, "g", 17990}}},

	// --- Детское питание (other) ---------------------------------------------
	{categoryID: "detskoe", purpose: "other", base: "Пюре фруктовое", brands: []string{"Gerber", "Спеленок"},
		sizes: []sizeSpec{{80, "g", 4990}, {120, "g", 6990}, {190, "g", 9990}}},
	{categoryID: "detskoe", purpose: "other", base: "Каша молочная", brands: []string{"Gerber", "Спеленок"},
		sizes: []sizeSpec{{200, "g", 7990}, {250, "g", 9490}, {400, "g", 13990}}},
	{categoryID: "detskoe", purpose: "other", base: "Сок детский", brands: []string{"Спеленок", "Gerber"},
		sizes: []sizeSpec{{100, "ml", 3490}, {200, "ml", 5990}, {300, "ml", 7990}}},

	// --- Хлопья и мюсли (grain) ----------------------------------------------
	{categoryID: "hlopkovye", purpose: "grain", base: "Хлопья кукурузные", brands: []string{"Мистраль", "Кэллогс"},
		sizes: []sizeSpec{{200, "g", 6490}, {350, "g", 10490}, {500, "g", 13990}}},
	{categoryID: "hlopkovye", purpose: "grain", base: "Мюсли с сухофруктами", brands: []string{"Кэллогс", "Мистраль"},
		sizes: []sizeSpec{{250, "g", 8990}, {400, "g", 13490}, {600, "g", 18990}}},

	// --- Бытовая химия (household) ---------------------------------------------
	{categoryID: "bytovaya-himiya", purpose: "household", base: "Гель для стирки", brands: []string{"Миф", "Tide"},
		sizes: []sizeSpec{{300, "ml", 9990}, {750, "ml", 19990}, {1300, "ml", 29990}}},
	{categoryID: "bytovaya-himiya", purpose: "household", base: "Средство для посуды", brands: []string{"Fairy", "Миф"},
		sizes: []sizeSpec{{300, "ml", 7990}, {450, "ml", 10990}, {900, "ml", 17990}}},
	{categoryID: "bytovaya-himiya", purpose: "household", base: "Губки для посуды", brands: []string{"Scotch-Brite", "Домовой"},
		sizes: []sizeSpec{{3, "pc", 3490}, {6, "pc", 5990}, {10, "pc", 8990}}},
	{categoryID: "bytovaya-himiya", purpose: "household", base: "Средство для окон", brands: []string{"Домовой", "Mr. Proper"},
		sizes: []sizeSpec{{300, "ml", 5990}, {500, "ml", 8490}, {1000, "ml", 13990}}},

	// --- Гигиена (hygiene) ------------------------------------------------------
	{categoryID: "gigiena", purpose: "hygiene", base: "Зубная паста", brands: []string{"Colgate", "Sensodyne"},
		sizes: []sizeSpec{{50, "ml", 6990}, {75, "ml", 9990}, {100, "ml", 12990}}},
	{categoryID: "gigiena", purpose: "hygiene", base: "Зубная щётка", brands: []string{"Colgate", "Oral-B"},
		sizes: []sizeSpec{{1, "pc", 4990}, {2, "pc", 7990}, {3, "pc", 10990}}},
	{categoryID: "gigiena", purpose: "hygiene", base: "Гель для душа", brands: []string{"Nivea", "Dove"},
		sizes: []sizeSpec{{250, "ml", 9990}, {400, "ml", 14990}, {500, "ml", 17990}}},
	{categoryID: "gigiena", purpose: "hygiene", base: "Шампунь", brands: []string{"Nivea", "Джонсон"},
		sizes: []sizeSpec{{250, "ml", 11990}, {400, "ml", 17990}, {600, "ml", 23990}}},
	{categoryID: "gigiena", purpose: "hygiene", base: "Салфетки влажные", brands: []string{"Nivea", "Libresse"},
		sizes: []sizeSpec{{15, "pc", 4990}, {30, "pc", 7990}, {60, "pc", 12990}}},
}
