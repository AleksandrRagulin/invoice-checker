package main

// Тестовые случаи для process. Каждый описывает:
//   input        — содержимое CSV, которое передаётся в process через strings.NewReader;
//   wantOut      — что должно оказаться в out (буфер stdout);
//   wantWarnings — сколько строк должно оказаться в errOut (буфер stderr);
//   wantErr      — должна ли process вернуть ошибку.
//
// Полный файл testdata/invoices.csv сюда не входит: его удобнее проверять
// отдельным тестом через os.Open и os.ReadFile("testdata/expected.txt").

const header = "invoice_no,vendor_id,vendor_name,date,amount,currency\n"

// emptyReport — отчёт без данных. Поведение для пустого ввода вы выбираете
// сами (см. README); здесь записано то, что программа выводит сейчас.
const emptyReport = "TOTALS\n\nDUPLICATES\n"

var processCases = []struct {
	name         string
	input        string
	wantOut      string
	wantWarnings int
	wantErr      bool
}{
	// --- Граничные случаи файла ---
	{
		name:    "пустой ввод",
		input:   "",
		wantOut: emptyReport,
	},
	{
		name:    "только заголовок",
		input:   header,
		wantOut: emptyReport,
	},
	{
		name:    "переводы строк Windows (CRLF)",
		input:   "invoice_no,vendor_id,vendor_name,date,amount,currency\r\nA,V1,N,2026-01-01,5.00,EUR\r\n",
		wantOut: "TOTALS\nV1 EUR 5.00 1\n\nDUPLICATES\n",
	},

	// --- Разбор суммы ---
	{
		name:    "целая сумма",
		input:   header + "A,V1,N,2026-01-01,99,EUR\n",
		wantOut: "TOTALS\nV1 EUR 99.00 1\n\nDUPLICATES\n",
	},
	{
		name:    "отрицательная целая сумма",
		input:   header + "A,V1,N,2026-01-01,-5,EUR\n",
		wantOut: "TOTALS\nV1 EUR -5.00 1\n\nDUPLICATES\n",
	},
	{
		name:    "копейки, на которых ломается float64",
		input:   header + "A,V1,N,2026-01-01,0.29,EUR\nB,V1,N,2026-01-01,1.15,EUR\n",
		wantOut: "TOTALS\nV1 EUR 1.44 2\n\nDUPLICATES\n",
	},
	{
		name:    "отрицательный итог меньше единицы",
		input:   header + "A,V1,N,2026-01-01,-0.50,EUR\nB,V1,N,2026-01-01,0.05,EUR\n",
		wantOut: "TOTALS\nV1 EUR -0.45 2\n\nDUPLICATES\n",
	},
	{
		name:    "большая сумма без потери точности",
		input:   header + "A,V1,N,2026-01-01,90071992547409.93,EUR\nB,V1,N,2026-01-01,0.01,EUR\n",
		wantOut: "TOTALS\nV1 EUR 90071992547409.94 2\n\nDUPLICATES\n",
	},
	{
		name: "неверные суммы пропускаются",
		input: header +
			"A,V1,N,2026-01-01,+5,EUR\n" + // знак плюс не разрешён
			"B,V1,N,2026-01-01,12.5,EUR\n" + // один знак после точки
			"C,V1,N,2026-01-01,12.505,EUR\n" + // три знака после точки
			"D,V1,N,2026-01-01,12.50.,EUR\n" + // лишняя точка
			"E,V1,N,2026-01-01,abc,EUR\n" + // не число
			"F,V1,N,2026-01-01,7.00,EUR\n", // единственная корректная
		wantOut:      "TOTALS\nV1 EUR 7.00 1\n\nDUPLICATES\n",
		wantWarnings: 5,
	},

	// --- Переполнение int64 ---
	// Самая большая сумма, которая помещается в int64 в центах:
	// 9223372036854775807 центов = 92233720368547758.07.
	{
		name:    "граница: максимальная сумма в центах",
		input:   header + "A,V1,N,2026-01-01,92233720368547758.07,EUR\n",
		wantOut: "TOTALS\nV1 EUR 92233720368547758.07 1\n\nDUPLICATES\n",
	},
	{
		name: "целая сумма не помещается в int64",
		input: header +
			"A,V1,N,2026-01-01,99999999999999999999,EUR\n" + // 20 цифр
			"B,V1,N,2026-01-01,1.00,EUR\n",
		wantOut:      "TOTALS\nV1 EUR 1.00 1\n\nDUPLICATES\n",
		wantWarnings: 1,
	},
	{
		name: "целая сумма переполняется при переводе в центы",
		input: header +
			"A,V1,N,2026-01-01,100000000000000000,EUR\n" + // помещается в int64, а умноженная на 100 — нет
			"B,V1,N,2026-01-01,1.00,EUR\n",
		wantOut:      "TOTALS\nV1 EUR 1.00 1\n\nDUPLICATES\n",
		wantWarnings: 1,
	},
	{
		name: "дробная сумма не помещается в int64",
		input: header +
			"A,V1,N,2026-01-01,92233720368547758.08,EUR\n" + // на один цент больше максимума
			"B,V1,N,2026-01-01,1.00,EUR\n",
		wantOut:      "TOTALS\nV1 EUR 1.00 1\n\nDUPLICATES\n",
		wantWarnings: 1,
	},

	// --- Остальные поля ---
	{
		name: "неверные даты пропускаются",
		input: header +
			"A,V1,N,2026-02-30,1.00,EUR\n" + // 30 февраля не существует
			"B,V1,N,01.10.2026,1.00,EUR\n" + // не тот формат
			"C,V1,N,2026-02-28,1.00,EUR\n",
		wantOut:      "TOTALS\nV1 EUR 1.00 1\n\nDUPLICATES\n",
		wantWarnings: 2,
	},
	{
		name: "обязательные поля из одних пробелов",
		input: header +
			"   ,V1,N,2026-01-01,1.00,EUR\n" +
			"A,  ,N,2026-01-01,1.00,EUR\n" +
			"B,V1,N,2026-01-01,1.00,  \n" +
			"C,V1,N,2026-01-01,1.00,EUR\n",
		wantOut:      "TOTALS\nV1 EUR 1.00 1\n\nDUPLICATES\n",
		wantWarnings: 3,
	},
	{
		name:    "пустое имя поставщика допустимо",
		input:   header + "A,V1,,2026-01-01,1.00,EUR\n",
		wantOut: "TOTALS\nV1 EUR 1.00 1\n\nDUPLICATES\n",
	},
	{
		name:    "запятая внутри кавычек",
		input:   header + "A,V1,\"Foods, d.o.o.\",2026-01-01,1.00,EUR\n",
		wantOut: "TOTALS\nV1 EUR 1.00 1\n\nDUPLICATES\n",
	},
	{
		name:         "неверное число полей",
		input:        header + "A,V1,N,2026-01-01,1,50,EUR\nB,V1,N,2026-01-01\nC,V1,N,2026-01-01,2.00,EUR\n",
		wantOut:      "TOTALS\nV1 EUR 2.00 1\n\nDUPLICATES\n",
		wantWarnings: 2,
	},

	// --- Группировка и дубликаты ---
	{
		name: "валюты не складываются, сортировка по поставщику и валюте",
		input: header +
			"A,V2,N,2026-01-01,1.00,USD\n" +
			"B,V2,N,2026-01-01,2.00,EUR\n" +
			"C,V1,N,2026-01-01,3.00,USD\n",
		wantOut: "TOTALS\nV1 USD 3.00 1\nV2 EUR 2.00 1\nV2 USD 1.00 1\n\nDUPLICATES\n",
	},
	{
		// Сортировка строковая, поэтому V10 идёт раньше V2.
		name: "строковая сортировка поставщиков",
		input: header +
			"A,V2,N,2026-01-01,1.00,EUR\n" +
			"B,V10,N,2026-01-01,1.00,EUR\n",
		wantOut: "TOTALS\nV10 EUR 1.00 1\nV2 EUR 1.00 1\n\nDUPLICATES\n",
	},
	{
		name: "дубликат с другим регистром, пробелами и суммой не попадает в итог",
		input: header +
			"inv-1,V1,N,2026-01-01,10.00,EUR\n" +
			" INV-1 ,V1,N,2026-01-02,999.00,EUR\n",
		wantOut: "TOTALS\nV1 EUR 10.00 1\n\nDUPLICATES\nV1 INV-1 2,3\n",
	},
	{
		name: "одинаковый номер у разных поставщиков — не дубликат",
		input: header +
			"INV-1,V1,N,2026-01-01,1.00,EUR\n" +
			"INV-1,V2,N,2026-01-01,1.00,EUR\n",
		wantOut: "TOTALS\nV1 EUR 1.00 1\nV2 EUR 1.00 1\n\nDUPLICATES\n",
	},
	{
		// Сломанные строки тоже считаются, поэтому дубликат — строка 4, а не 3.
		name: "номера строк учитывают пропущенные строки",
		input: header +
			"INV-1,V1,N,2026-01-01,1.00,EUR\n" +
			"BAD,V1,N,2026-99-01,1.00,EUR\n" +
			"INV-1,V1,N,2026-01-01,1.00,EUR\n",
		wantOut:      "TOTALS\nV1 EUR 1.00 1\n\nDUPLICATES\nV1 INV-1 2,4\n",
		wantWarnings: 1,
	},

	// --- Фатальная ошибка ---
	{
		// Так решили в коде: ошибка разбора CSV прерывает обработку,
		// отчёт не печатается.
		name:    "кавычка посреди поля",
		input:   header + "A\"B,V1,N,2026-01-01,1.00,EUR\n",
		wantOut: "",
		wantErr: true,
	},
}
