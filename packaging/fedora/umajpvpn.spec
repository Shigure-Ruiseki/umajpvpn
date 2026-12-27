Name:           umajpvpn
Version:        1.0.3
Release:        1%{?dist}
Summary:        Terminal VPN Gate client for Uma Musume JP
License:        MIT
URL:            https://github.com/Shigure-Ruiseki/umajpvpn
Requires:       openvpn
Requires:       bind-utils

%description
Terminal VPN Gate client for Uma Musume JP. Routes only the game API
through Japanese VPN Gate relays.

%install
mkdir -p %{buildroot}%{_datadir}/applications
install -Dpm0755 %{_sourcedir}/umajpvpn %{buildroot}%{_bindir}/umajpvpn
sed 's|^Exec=AppRun$|Exec=%{_bindir}/umajpvpn|' %{_sourcedir}/umajpvpn.desktop > %{buildroot}%{_datadir}/applications/umajpvpn.desktop
chmod 0644 %{buildroot}%{_datadir}/applications/umajpvpn.desktop
install -Dpm0644 %{_sourcedir}/umajpvpn.png %{buildroot}%{_datadir}/icons/hicolor/256x256/apps/umajpvpn.png

%files
%{_bindir}/umajpvpn
%{_datadir}/applications/umajpvpn.desktop
%{_datadir}/icons/hicolor/256x256/apps/umajpvpn.png

%changelog
* Sun Dec 27 2026 Shigure-Ruiseki - 1.0.3-1
- Initial native package