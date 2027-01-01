<p align="center">
  <img src="docs/images/banner.webp" alt="SafeStep: know the neighbourhood before you go. An illustrated map of Tehran below snowy mountains." width="100%">
</p>

<p align="center">
  <b>SafeStep helps visitors understand a neighbourhood before they go.</b><br>
  Everything on it comes from people who have been there.
</p>

<p align="center">
  <a href="#run-it">Run it</a> &nbsp;·&nbsp;
  <a href="docs/FRONTEND.md">Front end</a> &nbsp;·&nbsp;
  <a href="docs/RULES.md">How scores work</a> &nbsp;·&nbsp;
  <a href="docs/CONTRIBUTING.md">Contribute</a>
</p>

<br>

## Pick a place, see how it feels

<img src="docs/images/neighbourhood.webp" alt="The map of Tehran with Tajrish open, showing its overall score, the aspects that people rated in reviews and the button to write one." width="100%">

- **Scores** for daytime, night, phones, theft, being there alone and more. They come from reviews, and votes decide how much each review counts. A score from too few reviews is grey.
- **Reviews** from people who know the area, with stars, text, pictures or all of them.
- **Cats** that live on the map. Giving one a home helps to run SafeStep.

## Made for the phone in your hand

<img src="docs/images/phones.webp" alt="Four phones: the map of Tehran, the scores of Bazaar, the page for giving a cat a home, and the map of Shiraz in Persian." width="100%">

Tehran, Hamedan and Shiraz, in English and Persian. Install it as an app and keep a city for when you are offline.

## Run it

You need Node.js 22 or newer. The sample data needs no server and no database.

```bash
cd frontend && npm install && cd ..
make web-sample
```

Then open [localhost:3000](http://localhost:3000).

The website uses Next.js, TypeScript and Tailwind CSS. The server uses Go and PostgreSQL. To run all of it with Docker, see [Deploy SafeStep](docs/DEPLOY.md).

<br>

<p align="center">
  <sub>
    The scores in these pictures are sample data. Real scores are opinions, not a guarantee.<br>
    Map shapes © <a href="https://www.openstreetmap.org/copyright">OpenStreetMap contributors</a> &nbsp;·&nbsp; Code under the <a href="LICENSE">MIT Licence</a>
  </sub>
</p>
