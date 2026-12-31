#!/bin/sh

SOFFICE_PATH=/usr/bin/soffice
PID_FILE=/tmp/libreoffice-headless.pid

$SOFFICE_PATH --headless --pidfile=$PID_FILE --accept="socket,host=localhost,port=2002;urp;"


