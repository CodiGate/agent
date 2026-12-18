# Changelog

The add-on version is the agent version: each agent release is also an add-on update.

## 0.3.3

- The add-on now updates with every agent release. Before, it took the agent from the `latest` image once, when it was
  installed (Home Assistant only rebuilds an add-on when its version changes), so installs from before December 2026
  kept an old agent. This update brings agent 0.3.3: several edges (0.3.0), the post-quantum tunnel (0.3.1) and the
  0.3.2 fixes. The numbering jumps from 0.1.1 to follow the agent.

## 0.1.1

- Home Assistant is reached on the port it really listens on (80 on Home Assistant OS installed with 2026.8 or later), read from the Supervisor.
- Docs: since Home Assistant 2026.8 the trusted proxies are set in the UI, not in `configuration.yaml`.

## 0.1.0

- First version: Home Assistant and extra rules through the Codigate agent.
