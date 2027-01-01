Summary: Name-indexed data processing tool
Name: miller
Version: 6.25.0
Release: 1%{?dist}
License: BSD
Source: https://github.com/johnkerl/miller/releases/download/%{version}/miller-%{version}.tar.gz
URL: https://miller.readthedocs.io
# gcc for cgo transitive dependency
BuildRequires: golang
BuildRequires: gcc
BuildRequires: systemd-rpm-macros

%description
Miller (mlr) allows name-indexed data such as CSV and JSON files to be
processed with functions equivalent to sed, awk, cut, join, sort etc. It can
convert between formats, preserves headers when sorting or reversing, and
streams data where possible so its memory requirements stay small. It works
well with pipes and can feed "tail -f".

%prep
%autosetup

%build
make build

%check
make check

%install
make install

%files
%license LICENSE.txt
%doc README.md
%{_bindir}/mlr
%{_mandir}/man1/mlr.1*

%changelog
* Mon Dec 21 2026 John Kerl <kerl.john.r@gmail.com> - 6.25.0-1
- 6.25.0 release

* Sat Dec 5 2026 John Kerl <kerl.john.r@gmail.com> - 6.24.0-1
- 6.24.0 release

* Sat Nov 28 2026 John Kerl <kerl.john.r@gmail.com> - 6.23.1-1
- 6.23.1 release

* Sun Nov 22 2026 John Kerl <kerl.john.r@gmail.com> - 6.23.0-1
- 6.23.0 release

* Fri Sep 25 2026 John Kerl <kerl.john.r@gmail.com> - 6.22.0-1
- 6.22.0 release

* Mon Aug 10 2026 John Kerl <kerl.john.r@gmail.com> - 6.21.0-1
- 6.21.0 release

* Sat Jul 4 2026 John Kerl <kerl.john.r@gmail.com> - 6.20.2-1
- 6.20.2 release

* Sat Jul 4 2026 John Kerl <kerl.john.r@gmail.com> - 6.20.1-1
- 6.20.1 release

* Fri Jul 3 2026 John Kerl <kerl.john.r@gmail.com> - 6.20.0-1
- 6.20.0 release

* Fri Jun 19 2026 John Kerl <kerl.john.r@gmail.com> - 6.19.0-1
- 6.19.0 release

* Sun Apr 19 2026 John Kerl <kerl.john.r@gmail.com> - 6.18.1-1
- 6.18.1 release

* Sun Apr 19 2026 John Kerl <kerl.john.r@gmail.com> - 6.18.0-1
- 6.18.0 release

* Sat Feb 21 2026 John Kerl <kerl.john.r@gmail.com> - 6.17.0-1
- 6.17.0 release

* Fri Jan 2 2026 John Kerl <kerl.john.r@gmail.com> - 6.16.0-1
- 6.16.0 release

* Thu Aug 14 2025 John Kerl <kerl.john.r@gmail.com> - 6.15.0-1
- 6.15.0 release

* Fri Jul 4 2025 John Kerl <kerl.john.r@gmail.com> - 6.14.0-1
- 6.14.0 release

* Sat Oct 5 2024 John Kerl <kerl.john.r@gmail.com> - 6.13.0-1
- 6.13.0 release

* Sat Mar 16 2024 John Kerl <kerl.john.r@gmail.com> - 6.12.0-1
- 6.12.0 release

* Tue Jan 23 2024 John Kerl <kerl.john.r@gmail.com> - 6.11.0-1
- 6.11.0 release

* Wed Dec 13 2023 John Kerl <kerl.john.r@gmail.com> - 6.10.0-1
- 6.10.0 release

* Thu Aug 31 2023 John Kerl <kerl.john.r@gmail.com> - 6.9.0-1
- 6.9.0 release

* Sun Jun 4 2023 John Kerl <kerl.john.r@gmail.com> - 6.8.0-1
- 6.8.0 release

* Wed Mar 1 2023 John Kerl <kerl.john.r@gmail.com> - 6.7.0-1
- 6.7.0 release

* Sun Jan 1 2023 John Kerl <kerl.john.r@gmail.com> - 6.6.0-1
- 6.6.0 release

* Sun Nov 27 2022 John Kerl <kerl.john.r@gmail.com> - 6.5.0-1
- 6.5.0 release

* Sat Aug 20 2022 John Kerl <kerl.john.r@gmail.com> - 6.4.0-1
- 6.4.0 release

* Thu Jul 7 2022 John Kerl <kerl.john.r@gmail.com> - 6.3.0-1
- 6.3.0 release

* Fri Mar 18 2022 John Kerl <kerl.john.r@gmail.com> - 6.2.0-1
- 6.2.0 release

* Mon Mar 7 2022 John Kerl <kerl.john.r@gmail.com> - 6.1.0-1
- 6.1.0 release

* Sun Jan 9 2022 John Kerl <kerl.john.r@gmail.com> - 6.0.0-1
- 6.0.0 release

* Tue Mar 23 2021 John Kerl <kerl.john.r@gmail.com> - 5.10.2-1
- 5.10.2 release

* Sun Mar 21 2021 John Kerl <kerl.john.r@gmail.com> - 5.10.1-1
- 5.10.1 release

* Sun Nov 29 2020 John Kerl <kerl.john.r@gmail.com> - 5.10.0-1
- 5.10.0 release

* Wed Sep 02 2020 John Kerl <kerl.john.r@gmail.com> - 5.9.1-1
- 5.9.1 release

* Wed Aug 19 2020 John Kerl <kerl.john.r@gmail.com> - 5.9.0-1
- 5.9.0 release

* Mon Aug 03 2020 John Kerl <kerl.john.r@gmail.com> - 5.8.0-1
- 5.8.0 release

* Mon Mar 16 2020 John Kerl <kerl.john.r@gmail.com> - 5.7.0-1
- 5.7.0 release

* Sat Sep 21 2019 John Kerl <kerl.john.r@gmail.com> - 5.6.2-1
- 5.6.2 release

* Mon Sep 16 2019 John Kerl <kerl.john.r@gmail.com> - 5.6.1-1
- 5.6.1 release

* Thu Sep 12 2019 John Kerl <kerl.john.r@gmail.com> - 5.6.0-1
- 5.6.0 release

* Sat Aug 31 2019 John Kerl <kerl.john.r@gmail.com> - 5.5.0-1
- 5.5.0 release

* Tue May 28 2019 Stephen Kitt <steve@sk2.org> - 5.4.0-1
- Fix up for Fedora

* Sun Oct 14 2018 John Kerl <kerl.john.r@gmail.com> - 5.4.0-1
- 5.4.0 release

* Sat Jan 06 2018 John Kerl <kerl.john.r@gmail.com> - 5.3.0-1
- 5.3.0 release

* Thu Jul 20 2017 John Kerl <kerl.john.r@gmail.com> - 5.2.2-1
- 5.2.2 release

* Mon Jun 19 2017 John Kerl <kerl.john.r@gmail.com> - 5.2.1-1
- 5.2.1 release

* Sun Jun 11 2017 John Kerl <kerl.john.r@gmail.com> - 5.2.0-1
- 5.2.0 release

* Thu Apr 13 2017 John Kerl <kerl.john.r@gmail.com> - 5.1.0-1
- 5.1.0 release

* Sat Mar 11 2017 John Kerl <kerl.john.r@gmail.com> - 5.0.1-1
- 5.0.1 release

* Mon Feb 27 2017 John Kerl <kerl.john.r@gmail.com> - 5.0.0-1
- 5.0.0 release

* Sun Aug 21 2016 John Kerl <kerl.john.r@gmail.com> - 4.5.0-1
- 4.5.0 release

* Mon Apr 04 2016 John Kerl <kerl.john.r@gmail.com> - 3.5.0-1
- 3.5.0 release

* Sun Feb 14 2016 John Kerl <kerl.john.r@gmail.com> - 3.4.0-1
- 3.4.0 release

* Sun Feb 07 2016 John Kerl <kerl.john.r@gmail.com> - 3.3.2-1
- Initial spec-file submission for Miller
