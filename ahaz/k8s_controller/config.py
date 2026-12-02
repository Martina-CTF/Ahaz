from os import getenv

from .util.cidr import parse_ip_range
from .util.misc import str_to_bool

#
# General
#
LOGLEVEL = getenv("LOGLEVEL", "INFO").upper()
PUBLIC_DOMAINNAME = getenv("PUBLIC_DOMAINNAME", "ahaz.lan")

#
# Kubernetes
#
K8S_IP_RANGE = parse_ip_range(getenv("K8S_IP_RANGE", "10.42.0.0/24"))
K8S_POD_NETWORK, K8S_POD_NETMASK = K8S_IP_RANGE.split(" ")
K8S_IMAGEPULLSECRET_NAME = getenv("K8S_IMAGEPULLSECRET_NAME", "regcred")
K8S_IMAGEPULLSECRET_NAMESPACE = getenv("K8S_IMAGEPULLSECRET_NAMESPACE", "default")

#
# Team VPN
#
TEAM_PORT_RANGE_START = int(getenv("TEAM_PORT_RANGE_START", "31000"))
TEAM_PORT_RANGE_END = int(getenv("TEAM_PORT_RANGE_END", "32767"))
OVPN_IMAGE = getenv("OVPN_IMAGE", "lisenet/openvpn")
OVPN_TAG = getenv("OVPN_TAG", "latest")

#
# Crypto
#
CRYPTO_KEY_ALGO = getenv("CRYPTO_KEY_ALGO", "ed25519").lower()  # One of ed25519, rsa, ecdsa
CRYPTO_HASH_FUNCTION = getenv("CRYPTO_HASH_FUNCTION", "sha384").lower()  # One of sha256, sha384, sha512
CRYPTO_CERT_ORGANIZATION = getenv("CRYPTO_CERT_ORGANIZATION", "Ahaz")

# Used for encrypting the private key at-rest. It's not really equivalent to a real secret store,
# but at least makes a pure-DB compromise less useful.
# As if it matters anyways since we can just nuke all the certs and regenerate when it happens.
KEY_STORAGE_SECRET = getenv(
    "KEY_STORAGE_SECRET", "ifsomeonereadthisanddecidedtouseitonmydbiwouldsurebeinawholelotoftrouble"
)


#
# Database
#
DB_IP = getenv("DB_IP", None)
if DB_IP is None:
    raise ValueError("DB_IP environment variable is not set")
DB_DBNAME = getenv("DB_DBNAME", "ahaz")
DB_USERNAME = getenv("DB_USERNAME", "mongodb")
DB_PASSWORD = getenv("DB_PASSWORD", "I_LOVE_NOSQL!!!")

DB_TLS_ENABLED = str_to_bool(getenv("DB_TLS_ENABLED", "false"))
DB_TLS_CA_FILE = getenv("DB_TLS_CA_FILE", None)
DB_TLS_CLIENT_CERT = getenv("DB_TLS_CLIENT_CERT", None)
_db_tls_insecure = getenv("DB_TLS_INSECURE", None)
DB_TLS_INSECURE = str_to_bool(_db_tls_insecure) if _db_tls_insecure is not None else None

if DB_TLS_ENABLED and (DB_TLS_CA_FILE is None and bool(DB_TLS_INSECURE) is False):
    raise ValueError("DB_TLS_ENABLED is true, but no CA file is provided and DB_TLS_INSECURE is false")

#
# Redis / work queue
#
REDIS_URL = getenv("REDIS_URL", "redis://localhost:6379")
WORK_QUEUE_KEY = getenv("WORK_QUEUE_KEY", "work:runnable")
WORKER_COUNT = int(getenv("WORKER_COUNT", "4"))
WORKER_MAX_ATTEMPTS = int(getenv("WORKER_MAX_ATTEMPTS", "5"))
WORKER_LEASE_SECONDS = int(getenv("WORKER_LEASE_SECONDS", "30"))
RECOVERY_INTERVAL = int(getenv("RECOVERY_INTERVAL", "5"))
