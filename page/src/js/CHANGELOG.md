# CHANGELOG

- 同一函式內先用後宣告的 `const`（`_confirm.js` 的 `text`，密碼確認卡片拋 `ReferenceError` 而不顯示） → 宣告移到第一次使用之前｜待做（ESLint `no-use-before-define`、頁面渲染檢查）
