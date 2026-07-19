# Vtuber Button

ボタンを押すと、きよき一瓢さんの音声が再生されるVtuberボタンです。

`resources/static/audio` 配下にMP3ファイルを配置すると、ページアクセス時に音声ファイルを自動検出し、対応するボタンが生成されます。

## Features

- ボタン押下で音声を再生
- MP3ファイルを追加するだけでボタンを自動生成
- Spring Boot + Mavenで構成

## Usage

1. `src/main/resources/static/audio` にMP3ファイルを配置します。
