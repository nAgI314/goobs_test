# react_websocket
reactでwebsocketをテストするためのリポジトリ

別のアプリなどでwebsocketを送信した時に、正しく送信できているかを確かめるためにも使えます。

## 使い方
cloneしたら、それぞれ
```
cd .\server\
```
```
cd .\viewer\
```

### server
メッセージを送り続けるサーバーを起動
```
go run main.go
```
### viewer
メッセージを受信するwebアプリを起動
```
npm i
npm run dev
```
