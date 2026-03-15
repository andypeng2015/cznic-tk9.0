# Description
This extension tried to determine the current theme preference.
The preference can be anyone of:

1. UnknownTheme
   This indicates that the application was unable to determine the theme preference.
1. LightTheme
   This indicates that the user selected a light theme preference.
1. DarkTheme
   This indicates that the user selected a dark theme preference.
1. NoPreferredTheme
   This indicates that the user has not selected a theme preference.

# Implementations

## Windows
On Windows the extension reads the registry of the current user to determine the preference.

## Darwin
On Mac the application calls the `defaults` application to read the `AppleInterfaceStyle` key from the global settings.
If the key does not exist, Mac is configured to use the light theme.
Currently, if the key is configured it responds with `Dark`.

## Linux
On Linux, there is currently only reading of the gdbus implemented.
The implementation is dependent on the desktop and requires that the preferences are exposed via gdbus.
There are numerous other ways how this information can be obtained but require information from users that are running into issues.

The following invocation is used to derive the theme preference and the result is parsed based on this [documentation](https://flatpak.github.io/xdg-desktop-portal/docs/doc-org.freedesktop.portal.Settings.html)

```bash
gdbus call --session \
  --dest=org.freedesktop.portal.Desktop \
  --object-path=/org/freedesktop/portal/desktop \
  --method=org.freedesktop.portal.Settings.Read \
  org.freedesktop.appearance \
  color-scheme
```

The script [investigate.sh](investigate.sh) can provide leads which key combination or path combination provides desired information.
This script checks for `gsettings` and `dconf` and then queries/selects plausible keys for the scheme preference.
The script should be used in the following manner:
1. Execute Script
1. Switch Theme Preference
1. Execute Script again
1. Compare output of both runs