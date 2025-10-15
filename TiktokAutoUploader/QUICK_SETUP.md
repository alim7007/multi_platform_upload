# TikTok Uploader - Quick Setup After Git Clone

## Install Prerequisites
```bash
brew install python@3.11
brew install ffmpeg
brew install node
```

## Setup
```bash
cd TiktokAutoUploader
rm -rf .git
python3.11 -m venv venv
source venv/bin/activate
```

## Fix requirements.txt
```bash
sed -i '' 's/selenium==4.17.2/selenium>=4.18.1/' requirements.txt
sed -i '' 's/pyee==8.2.2/pyee>=11.0.0/' requirements.txt
sed -i '' 's/urllib3$/urllib3<2.0.0/' requirements.txt
sed -i '' 's/websockets$/websockets>=12.0/' requirements.txt
sed -i '' '/pyppeteer/d' requirements.txt
```

## Install
```bash
pip install --upgrade pip
pip install -r requirements.txt
pip uninstall undetected-chromedriver -y
pip install undetected-chromedriver==3.5.4
cd tiktok_uploader/tiktok-signature/
npm i
cd ../..
mkdir -p CookiesDir VideosDirPath
```

## Login
```bash
python cli.py login -n my_account
```

## Test
```bash
python cli.py upload --user my_account -v VideosDirPath/test.mp4 -t "Test"
```

## Deactivate
```bash
deactivate
```