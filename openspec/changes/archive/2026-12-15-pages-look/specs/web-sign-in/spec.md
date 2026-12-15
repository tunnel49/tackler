## ADDED Requirements

### Requirement: The service serves its own stylesheet
`GET /style.css` SHALL answer 200 with `Content-Type: text/css; charset=utf-8` and the security
headers of every answer, asking no fake, and every HTML page of the service SHALL link it as its
stylesheet and load nothing from another origin.

#### Scenario: The stylesheet
- **WHEN** a browser asks for `GET /style.css`
- **THEN** the answer is 200 with `Content-Type: text/css; charset=utf-8` and the five headers of "Every answer carries the security headers", and no request reached any fake

#### Scenario: Every page links the stylesheet
- **WHEN** a browser asks for `GET /` without a session, `GET /signin` with no version of the sign-in secret, `GET /setup?app=t49-tackler-signin`, comes back from that setup with its code, and asks for `GET /` signed in
- **THEN** each page holds `<link rel="stylesheet" href="/style.css">` and no `src=` or `href=` attribute naming `http` on a `link`, `img` or `script` element

### Requirement: The Create page summarizes the manifest
The Create page SHALL show the App's name, its description, each of its `default_permissions` as
`<permission>: <level>` and its callback addresses as text, and the full manifest only inside a
folded `<details>` element.

#### Scenario: The Create page's summary
- **WHEN** a browser asks for `GET /setup?app=t49-tackler-labels`
- **THEN** the page shows `t49-tackler-labels` and `issues: write` outside the `<details>` element, and the manifest's JSON inside it
