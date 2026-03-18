#!/bin/bash
set -eou pipefail

if [ -x "$(which gsettings)" ]; then
    echo "Application available: gsettings"
    for gschema in $(gsettings list-schemas | grep interface); do
        for gkey in $(gsettings list-keys $gschema | grep -E "color|theme|scheme"); do
            echo "Possible lead: $gschema -> $gkey: $(gsettings get "$gschema" "$gkey")"
        done
    done
else
    echo "Application unavailable: gsettings"
fi

if [ -x "$(which dconf)" ]; then
    echo "Application available: dconf"
    for dpath in $(dconf dump / | grep interface | tr -d '[]'); do
        for dkey in $(dconf list "/$dpath/" | grep -E "color|theme|scheme"); do
            echo "Possible lead: $dpath / $dkey: $(dconf read "/$dpath/$dkey")"
        done
    done
else
    echo "Application unavailable: dconf"
fi