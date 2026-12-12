| Method | Path | Notes |
|---|---|---|
| GET | `/ping` | `pong` |
| GET | `/task` | List task definition names |
| GET | `/task/<id>` | Latest version; 404 if missing |
| PUT | `/task/<id>` | Body: `Task`. 201 created/changed, 200 identical |
| DELETE | `/task/<id>` | Deletes latest version; `?all=true` deletes all. 204 |
| GET | `/team` | List teams |
| GET | `/team/<id>` | Team incl. port, namespace status |
| PUT | `/team/<id>` | Create team (reserve port, enqueue setup). 201, or 200 if exists |
| DELETE | `/team/<id>` | Delete team. 202 |
| GET | `/team/<id>/namespace` | Pods in namespace; `?show_invisible=true` |
| PUT | `/team/<team>/namespace/<task>` | Start challenge. 202, or 200 with pods if running |
| DELETE | `/team/<team>/namespace/<task>` | Stop challenge. 202 |
| GET | `/team/<id>/user` | Users with `.ovpn` configs |
| GET | `/team/<id>/user/<user_id>` | One user's `.ovpn` config |
| PUT | `/team/<id>/user/<user_id>` | Create user / issue cert. 202, or 200 if exists |
| PATCH | `/team/<id>/user/<user_id>` | `vpn_config` key in body re-issues cert. 202, else 200 |
| DELETE | `/team/<id>/user/<user_id>` | Delete user cert. 202 |
| GET | `/events` | SSE stream: pod, cert and work events |
