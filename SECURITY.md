# Security

## Report a problem in private

Please do not open a public issue for a security problem. Use [Report a vulnerability](https://github.com/davimatosms/cubetrail/security/advisories/new): only the maintainer can read it.

Tell us:

- what someone could do with the problem
- the steps to see it happen
- the CubeTrail version, at the end of the Settings page

Remove passwords, keys and private code. CubeTrail is maintained by one person in their free time, so there is no promised response time.

## Supported version

Only the latest version, on [cubetrail.vercel.app](https://cubetrail.vercel.app), gets fixes.

## What counts

- An agent without full access doing something that should ask first
- A command writing outside the project without permission
- A password, key or token showing up in a log, an error, an event or the database
- Another program or web page controlling the CubeTrail server on your computer

## What is known

- **Full access** removes the questions and limits for one agent, by design. A malicious page or file could make that agent delete files or send passwords. It is off until you turn it on.
- The Mac app updates itself only after you click. It installs a file only when our signing key confirms its version, size and content, so a changed file on the site is refused. Someone with that key could publish a false update.
- The app is not notarized by Apple yet, so macOS shows a warning when you install it.

[Architecture](ARCHITECTURE.md) (in Portuguese) explains how permissions, isolation and keys work.
