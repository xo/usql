# Maintainer: Kenneth Shaw <kenshaw at gmail dot com>

# This file is contrib/aur/usql-bin/PKGBUILD of xo/usql. The workflow aur.yml
# publishes it, so do not change it in the AUR.

pkgname=usql-bin
pkgver=0.22.1
pkgrel=2
pkgdesc='A universal command-line interface for SQL databases'
arch=('x86_64' 'armv6h' 'armv7h' 'aarch64')
url="https://usql.app"
_repo="https://github.com/xo/usql"
license=(MIT)
depends=('glibc' 'libgcc' 'libstdc++')
optdepends=('unixodbc: open databases through ODBC')
provides=(usql)
conflicts=(usql)

source=("$pkgname-$pkgver-README.md::https://raw.githubusercontent.com/xo/usql/refs/tags/v$pkgver/README.md")
source_x86_64=("$_repo/releases/download/v$pkgver/usql-$pkgver-linux-amd64.tar.bz2")
source_armv6h=("$_repo/releases/download/v$pkgver/usql-$pkgver-linux-arm.tar.bz2")
source_armv7h=("$_repo/releases/download/v$pkgver/usql-$pkgver-linux-arm.tar.bz2")
source_aarch64=("$_repo/releases/download/v$pkgver/usql-$pkgver-linux-arm64.tar.bz2")

sha256sums=('f8c11d14acbe3325a0085121c80592f6c33d482791f18e49588180f04e78226a')
sha256sums_x86_64=('78c3a9601ffbc03527c50e6efd99b19572562e095e2493e93029650ccc23bf43')
sha256sums_armv6h=('4e2b23d9380caf2d07e13ce90f5f04bdba3ee0ec17e9ccf849eef976d1ca7a26')
sha256sums_armv7h=('4e2b23d9380caf2d07e13ce90f5f04bdba3ee0ec17e9ccf849eef976d1ca7a26')
sha256sums_aarch64=('0ab474cd4872ac8864d412bc6476dbc20dc3927a194aeaf093858ca990334feb')

check() {
    ./usql --version
}

package() {
    install -Dm755 usql -t "$pkgdir/usr/bin"
    install -Dm644 "$pkgname-$pkgver-README.md" -t "$pkgdir/usr/share/doc/$pkgname"
    install -Dm644 LICENSE -t "$pkgdir/usr/share/licenses/$pkgname"
    install -Dm644 usql.1 usql-commands.1 -t "$pkgdir/usr/share/man/man1"
    install -Dm644 usqlrc.5 -t "$pkgdir/usr/share/man/man5"

    # Generate and install shell completions
    install -dm755 "${pkgdir}/usr/share/bash-completion/completions"
    install -dm755 "${pkgdir}/usr/share/zsh/site-functions"
    install -dm755 "${pkgdir}/usr/share/fish/vendor_completions.d"

    "${pkgdir}/usr/bin/usql" --completion-script-bash > "${pkgdir}/usr/share/bash-completion/completions/usql"
    "${pkgdir}/usr/bin/usql" --completion-script-zsh > "${pkgdir}/usr/share/zsh/site-functions/_usql"
    "${pkgdir}/usr/bin/usql" --completion-script-fish > "${pkgdir}/usr/share/fish/vendor_completions.d/usql.fish"
}
