const SHEETS = {
  budgets: { name: 'Бюджеты', headers: ['Категория', 'Лимит', 'Период', 'Статус'] },
  transactions: { name: 'Транзакции', headers: ['Дата', 'Категория', 'Сумма', 'Описание', 'Статус'] },
  report: { name: 'Отчёт', headers: ['Категория', 'Потрачено', 'Лимит', '% бюджета'] },
};

function onOpen() {
  SpreadsheetApp.getUi()
    .createMenu('Cashapp')
    .addItem('Подготовить листы', 'setupSheets')
    .addItem('Адрес API', 'configureApi')
    .addSeparator()
    .addItem('Регистрация', 'registerUser')
    .addItem('Вход', 'loginUser')
    .addSeparator()
    .addItem('Отправить бюджеты', 'sendBudgets')
    .addItem('Отправить транзакции', 'sendTransactions')
    .addItem('Получить отчёт', 'loadReport')
    .addSeparator()
    .addItem('Включить автоотправку транзакций', 'enableAutoSend')
    .addItem('Выключить автоотправку', 'disableAutoSend')
    .addToUi();
}

function setupSheets() {
  const ss = SpreadsheetApp.getActive();
  Object.values(SHEETS).forEach(({ name, headers }) => {
    const sheet = ss.getSheetByName(name) || ss.insertSheet(name);
    if (sheet.getLastRow() === 0) {
      sheet.appendRow(headers);
      sheet.getRange(1, 1, 1, headers.length).setFontWeight('bold');
    }
    sheet.setFrozenRows(1);
  });
  ss.getSheetByName(SHEETS.transactions.name).getRange('A2:A').setNumberFormat('yyyy-mm-dd');
}

function configureApi() {
  const url = prompt_('Публичный адрес Gateway, например https://xxxx.trycloudflare.com');
  if (!url) return;
  if (!/^https?:\/\/[^/]+/.test(url)) {
    throw new Error('Адрес должен начинаться с http:// или https://');
  }
  const props = PropertiesService.getUserProperties();
  props.setProperty('API_URL', url.trim().replace(/\/+$/, ''));
  props.deleteProperty('TOKEN');
  toast_('Адрес сохранён, выполните вход');
}

function registerUser() {
  authenticate_(true);
}

function loginUser() {
  authenticate_(false);
}

function authenticate_(register) {
  const login = prompt_('Логин');
  if (!login) return;
  const password = prompt_('Пароль (в таблице не сохраняется)');
  if (!password) return;

  if (register) {
    request_('post', '/api/auth/register', { login, password }, true);
  }
  const token = request_('post', '/api/auth/login', { login, password }, true);
  PropertiesService.getUserProperties().setProperty('TOKEN', token.access_token);
  toast_('Вход выполнен');
}

function sendBudgets() {
  const sheet = sheet_(SHEETS.budgets.name);
  const rows = dataRows_(sheet, 4);

  rows.forEach(({ row, values }) => {
    const [category, limit, period] = values;
    if (!category) return;
    try {
      request_('post', '/api/budgets', { category: String(category).trim(), limit: Number(limit), period: String(period || '') });
      sheet.getRange(row, 4).setValue('OK');
    } catch (e) {
      sheet.getRange(row, 4).setValue(e.message);
    }
  });
  toast_('Бюджеты отправлены');
}

function sendTransactions() {
  const sheet = sheet_(SHEETS.transactions.name);
  let sent = 0;
  dataRows_(sheet, 5).forEach(({ row, values }) => {
    if (sendTransactionRow_(sheet, row, values)) sent++;
  });
  toast_('Отправлено транзакций: ' + sent);
}

function sendTransactionRow_(sheet, row, values) {
  const [date, category, amount, description, state] = values;
  if (state || !date || !category || amount === '') return false;

  try {
    const tx = request_('post', '/api/transactions', {
      date: formatDate_(date),
      category: String(category).trim(),
      amount: Number(amount),
      description: String(description || ''),
    });
    sheet.getRange(row, 5).setValue('OK #' + tx.id);
    return true;
  } catch (e) {
    sheet.getRange(row, 5).setValue(e.message);
    return false;
  }
}

function loadReport() {
  const today = new Date();
  const tz = SpreadsheetApp.getActive().getSpreadsheetTimeZone();
  const defaultFrom = Utilities.formatDate(new Date(today.getFullYear(), today.getMonth(), 1), tz, 'yyyy-MM-dd');
  const defaultTo = Utilities.formatDate(today, tz, 'yyyy-MM-dd');

  const from = prompt_('Начало периода (YYYY-MM-DD), пусто — ' + defaultFrom) || defaultFrom;
  const to = prompt_('Конец периода (YYYY-MM-DD), пусто — ' + defaultTo) || defaultTo;

  const report = request_('get', '/api/reports/summary?from=' + encodeURIComponent(from) + '&to=' + encodeURIComponent(to));

  const sheet = sheet_(SHEETS.report.name);
  sheet.clearContents();
  sheet.getRange(1, 1).setValue('Отчёт за ' + report.from + ' — ' + report.to).setFontWeight('bold');
  sheet.getRange(2, 1, 1, 4).setValues([SHEETS.report.headers]).setFontWeight('bold');

  const rows = report.categories.map((c) => [c.category, c.spent, c.limit || '', c.limit ? c.percent / 100 : '']);
  if (rows.length) {
    sheet.getRange(3, 1, rows.length, 4).setValues(rows);
    sheet.getRange(3, 4, rows.length, 1).setNumberFormat('0.00%');
  }
  sheet.getRange(rows.length + 3, 1, 1, 2).setValues([['Итого', report.total]]).setFontWeight('bold');
  toast_('Отчёт обновлён');
}

function enableAutoSend() {
  disableAutoSend();
  ScriptApp.newTrigger('handleEdit').forSpreadsheet(SpreadsheetApp.getActive()).onEdit().create();
  toast_('Новые строки на листе «Транзакции» будут отправляться автоматически');
}

function disableAutoSend() {
  ScriptApp.getProjectTriggers()
    .filter((t) => t.getHandlerFunction() === 'handleEdit')
    .forEach((t) => ScriptApp.deleteTrigger(t));
}

function handleEdit(e) {
  const sheet = e.range.getSheet();
  if (sheet.getName() !== SHEETS.transactions.name) return;

  const row = e.range.getRow();
  if (row < 2) return;

  const values = sheet.getRange(row, 1, 1, 5).getValues()[0];
  sendTransactionRow_(sheet, row, values);
}

function request_(method, path, body, isPublic) {
  const props = PropertiesService.getUserProperties();
  const baseUrl = props.getProperty('API_URL');
  if (!baseUrl) throw new Error('Сначала укажите адрес API');

  const options = { method, muteHttpExceptions: true, headers: {} };
  if (!isPublic) {
    const token = props.getProperty('TOKEN');
    if (!token) throw new Error('Сначала выполните вход');
    options.headers.Authorization = 'Bearer ' + token;
  }
  if (body !== undefined) {
    options.contentType = 'application/json';
    options.payload = JSON.stringify(body);
  }

  const response = UrlFetchApp.fetch(baseUrl + path, options);
  const code = response.getResponseCode();
  const text = response.getContentText();
  const data = text ? JSON.parse(text) : {};

  if (code === 401 && !isPublic) props.deleteProperty('TOKEN');
  if (code >= 400) throw new Error(code + ': ' + (data.error || text));
  return data;
}

function dataRows_(sheet, width) {
  const last = sheet.getLastRow();
  if (last < 2) return [];
  return sheet
    .getRange(2, 1, last - 1, width)
    .getValues()
    .map((values, i) => ({ row: i + 2, values }));
}

function sheet_(name) {
  const sheet = SpreadsheetApp.getActive().getSheetByName(name);
  if (!sheet) throw new Error('Нет листа «' + name + '», выполните «Подготовить листы»');
  return sheet;
}

function formatDate_(value) {
  if (value instanceof Date) {
    return Utilities.formatDate(value, SpreadsheetApp.getActive().getSpreadsheetTimeZone(), 'yyyy-MM-dd');
  }
  return String(value).trim();
}

function prompt_(title) {
  const ui = SpreadsheetApp.getUi();
  const result = ui.prompt(title, ui.ButtonSet.OK_CANCEL);
  return result.getSelectedButton() === ui.Button.OK ? result.getResponseText().trim() : '';
}

function toast_(message) {
  SpreadsheetApp.getActive().toast(message, 'Cashapp');
}
