# Cyclotron

Cyclotron is the Timeful fork used by the [TIC project hub](https://github.com/emidev22/toremical)
for cycle availability and mission scheduling.

## Status

The fork supports Discord-linked availability, a shared schedule per cycle,
and roster-filtered mission views. Kevin owns campaign participation rules,
and the assigned GM confirms the session time.

## Local development and deployment

Use [compose.yaml](compose.yaml) and [.env.example](.env.example) to run the
service with MongoDB. See the [deployment guide](DEPLOYMENT.md) for setup and
the [Kevin integration guide](KEVIN_INTEGRATION.md) for Discord OAuth,
integration credentials, and the REST API.

## License and attribution

Cyclotron is based on [Timeful](https://github.com/schej-it/timeful.app) and
retains its [GNU Affero General Public License v3](LICENSE). The TIC fork adds
Discord identity, shared cycle availability, roster-filtered mission views,
and an integration API for Kevin. The Cyclotron rebrand was added in December
2026.

## Upstream Timeful

<div align="center">
  
<img src="./.github/assets/images/logo.svg" width="200px" alt="Timeful logo" />

</div>
<br />
<div align="center">

[![License: AGPL v3](https://img.shields.io/badge/License-AGPL_v3-orange.svg)](https://www.gnu.org/licenses/agpl-3.0)
[![Donate](https://img.shields.io/badge/-Donate%20with%20Paypal-blue?logo=paypal)](https://www.paypal.com/donate/?hosted_button_id=KWCH6LGJCP6E6)
[![X (formerly Twitter) Follow](https://img.shields.io/twitter/follow/timeful_app?label=%40timeful_app&labelColor=white)](https://x.com/timeful_app)
[![Discord](https://img.shields.io/badge/-Join%20Discord-7289DA?logo=discord&logoColor=white)](https://discord.gg/v6raNqYxx3)
[![Subreddit subscribers](https://img.shields.io/reddit/subreddit-subscribers/schej?label=join%20r%2Fschej)](https://www.reddit.com/r/schej/)

</div>

<img src="./.github/assets/images/hero.jpg" alt="Timeful hero" />

Timeful is a scheduling platform helps you find the best time for a group to meet. It is a free availability poll that is easy to use and integrates with your calendar.

Hosted version of the site: https://timeful.app

Built with [Vue 2](https://github.com/vuejs/vue), [MongoDB](https://github.com/mongodb/mongo), [Go](https://github.com/golang/go), and [TailwindCSS](https://github.com/tailwindlabs/tailwindcss)

## Demo

[![demo video](http://markdown-videos-api.jorgenkh.no/youtube/vFkBC8BrkOk)](https://www.youtube.com/watch?v=vFkBC8BrkOk)

## Features

- See when everybody's availability overlaps
- Easily specify date + time ranges to meet between
- Google calendar, Outlook, Apple calendar integration
- "Available" vs. "If needed" times
- Determine when a subset of people are available
- Schedule across different time zones
- Email notifications + reminders
- Duplicating polls
- Availability groups - stay up to date with people's real-time calendar availability
- Export availability as CSV
- Only show responses to event creator

## Plugin API

Read these docs to design your own browser plugins to get + set availability on Timeful events programmatically!

[Plugin API Docs](./PLUGIN_API_README.md)

## Self-hosting

See the [Deployment Guide](./DEPLOYMENT.md) for Docker Compose and NixOS setup instructions.
