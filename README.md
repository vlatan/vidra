Vidra
=====

Live: [https://factualdocs.com](https://factualdocs.com)

Web app made using Golang, HTML, CSS, JavaScript, PostgreSQL and Redis. It's basically a video library automatically fetching and postng videos from predetermined sources (YouTube playlists), utilizing the [YouTube API](https://developers.google.com/youtube/v3/docs).

Features
--------

A separate worker via cron job goes through the playlists (the video sources) stored in the database and checks if there are any new videos posted and automatically posts the videos if any. The worker uses Gemini API to also write short synopsis and extract basic credits. The app is autonomous in that regard. The admin can also manually post videos and add new video sources (playlists).

The worker validates the videos against multiple criteria such as:

- not already posted
- 30+ minutes in length
- must be public
- not age restricted
- not region restricted
- embeddable
- must have English audio, title and description, and
- it is not an ongoing or scheduled broadcast

Once the video satisfies all of this criteria it is validated and whitelisted to be automatically posted.

Users can login via Google, Github and LinkedIn. The app doesn't store passwords so naturally it makes use of their OAuth 2.0 protocol for authorization..

Screenshot
----------

![factualdocs.com homepage showing grid of documenataries](screenshot.png)

Configuration
-------------

Requires [Docker](https://docs.docker.com/engine/install/) with the Compose plugin.

Download the source code from the [latest release](https://github.com/vlatan/vidra/releases/latest) - "Source code (zip)" - and unzip it.  
Or clone this repo using the latest release tag.

```bash
git clone --branch <latest tag> https://github.com/vlatan/vidra
```

### Environment

Copy the [example.env](example.env) file as `.env`

```bash
cp example.env .env
```

Set `DEBUG` to `true`, as well as populate the `.env` file with real values.

The secret keys (`AUTH_KEY`, `ENCRYPTION_KEY`) need to be `base64` encoded. You can use the following recommended snippet from [gorilla/sessions](https://github.com/gorilla/sessions) to generate keys and encode them to `base64`:

```golang
key := securecookie.GenerateRandomKey(32)
log.Println(base64.StdEncoding.EncodeToString(key))
```

### Setup local HTTPS

The quickest way to mimic locally-trusted HTTPS access is to install a CA (Certificate Authority) and generate certificates signed with that authority. There are several tools that can do this very easy but we'll use `mkcert`.

Install `mkcert` and create and install a local CA in the system root store.

```bash
sudo apt install libnss3-tools
go install filippo.io/mkcert@latest
mkcert -install
```

Generate a private key and certificate for the same **DOMAIN** defined in your `.env` file. The snippet below generates a certificate for `dev.domain.com` as well as for `"*.dev.domain.com"`.

```bash
DOMAIN=dev.domain.com && \
DIR=certs && \
mkdir -p $DIR && \
mkcert -key-file $DIR/local.key \
-cert-file $DIR/local.crt \
$DOMAIN "*.${DOMAIN}"
```

Also edit your local `/etc/hosts` and map `127.0.0.1` to `dev.domain.com` and `dash.dev.domain.com`.

```bash
# /etc/hosts
127.0.0.1       dev.domain.com
127.0.0.1       dash.dev.domain.com
```

In this example the app will be accessed at `https://dev.domain.com` and the traefik dashboard at `https://dash.dev.domain.com`.

Running locally
---------------

```bash
docker compose up --build --detach --remove-orphans # build and start services
docker compose logs -f app # see the app logs
docker compose run --rm --build worker # run the worker
docker compose run --rm --build backup # run the backup
docker compose down --remove-orphans && docker system prune --force # stop services
```

The app will run with [air](https://github.com/air-verse/air) which will provide live reloading.

Running in production
---------------------

Each service (app, worker, backup) has its own published image, tagged with the release version: [packages](https://github.com/vlatan?tab=packages&repo_name=vidra).

License
-------

[![License: GNU GPLv3](https://img.shields.io/badge/License-GPLv3-blue.svg?label=License)](/LICENSE "License: GNU GPLv3")
