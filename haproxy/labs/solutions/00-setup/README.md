# Local verification from labs/00-setup

~~~console
$ python3 --version
Python 3.12.16
~~~

~~~console
$ haproxy -v
HAProxy version 3.0.11-1+deb13u5 2026/11/18 - https://haproxy.org/
Status: long-term supported branch - will stop receiving fixes around Q2 2029.
Known bugs: http://www.haproxy.org/bugs/bugs-3.0.11.html
Running on: Linux 6.18.64 #1 SMP Fri Nov 20 00:21:14 UTC 2026 x86_64
~~~

~~~console
$ openssl version
OpenSSL 3.5.10 1 Dec 2026 (Library: OpenSSL 3.5.10 1 Dec 2026)
~~~

~~~console
$ python3 check.py
Python 3.12.16
HAProxy version 3.0.11-1+deb13u5 2026/11/18 - https://haproxy.org/
OpenSSL 3.5.10 1 Dec 2026 (Library: OpenSSL 3.5.10 1 Dec 2026)
Unix sockets unavailable. Using temporary loopback TCP.
PASS HTTP GET / expected blue got blue
PASS Runtime API expected True got True
PASS Lab 00
~~~

_Updated: 2026-12-17_
