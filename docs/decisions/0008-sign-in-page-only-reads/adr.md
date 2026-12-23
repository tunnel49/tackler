# Tackler's web page only reads

**Decided:** the page where the owner signs in has read access to GitHub at most. It has an address of its own,
and the token stays on the server. Whatever changes something is a click on github.com, which the page links to.

**For your change**
- Don't give the sign-in App a write permission, nor the right to start workflows.
- A button that changes something links to the place on github.com where it is done.
- No token, code or secret reaches the browser, and no page holds a script.
- Don't put a page that signs people in on GitHub Pages: all of the organization's pages share one address
  there.

**Turned down**
- A WebAssembly page on GitHub Pages that holds a token and starts workflows: chosen first, then dropped after
  a security review. Starting Apply is the approval ([0004](../0004-starting-apply-is-the-approval/adr.md)), so a
  script must not be able to do it.

**Look again when** the flow for organization settings is designed
([tackler#260](https://github.com/tunnel49/tackler/issues/260)). It has the same service pass on a token that
can write, so it has to say how that fits.

**Evidence:** 2026-12-13, the security review in
[tackler#9](https://github.com/tunnel49/tackler/issues/9).
