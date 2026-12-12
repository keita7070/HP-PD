# HP-PD

学校の授業で作成する、先生と研究室を紹介するホームページです。

| 役割 | 使用技術 |
|---|---|
| フロントエンド | React + TypeScript（Vite） |
| バックエンド | Go |

## 必要なもの

- Ubuntu（Windowsの場合はWSL）
- Git
- Node.js 26
- Go 1.26.3以上

コマンドはすべてUbuntuのターミナルで実行します。

## 初回の準備

### 1. Node.jsを入れる

```bash
curl -o- https://raw.githubusercontent.com/nvm-sh/nvm/v0.40.3/install.sh | bash
source ~/.bashrc
nvm install 26
node --version
```

### 2. Goを入れる

すでに入っているGoは、このバージョンに置き換わります。
ARM版のPCでは、`amd64`を`arm64`に変えてください。

```bash
cd ~
curl -LO https://go.dev/dl/go1.26.3.linux-amd64.tar.gz
sudo rm -rf /usr/local/go
sudo tar -C /usr/local -xzf go1.26.3.linux-amd64.tar.gz
echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.bashrc
source ~/.bashrc
go version
```

### 3. コードを取得する

```bash
cd ~
git clone https://github.com/keita7070/HP-PD.git
cd HP-PD/frontend
npm ci
```

## 起動方法

ターミナルを2つ開き、両方を同時に動かします。

```bash
# ターミナル1：バックエンド
cd ~/HP-PD/backend
go run .
```

```bash
# ターミナル2：フロントエンド
cd ~/HP-PD/frontend
npm run dev
```

次の2つを開いて確認します。

- http://localhost:8080/api/health に`{"status":"ok"}`と表示される
- http://localhost:5173 に画面が表示される

終了するときは、それぞれのターミナルで`Ctrl + C`を押します。

## 開発の進め方

`main`には直接pushせず、作業ごとにブランチを作ります。

```bash
git switch main
git pull
git switch -c feature/作業名
```

作業が終わったらpushし、GitHubでPull Requestを作成します。

```bash
git add .
git commit -m "変更内容"
git push -u origin feature/作業名
```

`git pull`のあとに`package-lock.json`が変わっていたら、`frontend`で`npm ci`を実行してください。

## 困ったとき

**`address already in use`と出る、またはフロントが5174で起動する**

前に起動したサーバーが残っています。次のコマンドで番号（pid）を調べて止めます。

```bash
ss -ltnp | grep -E '5173|8080'
kill 番号
```