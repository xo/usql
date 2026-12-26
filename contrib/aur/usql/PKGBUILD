# Maintainer: Kenneth Shaw <kenshaw at gmail dot com>

# This file is contrib/aur/usql/PKGBUILD of xo/usql. The workflow aur.yml
# publishes it, so do not change it in the AUR.

pkgname=usql
pkgver=0.22.1
pkgrel=2
pkgdesc='A universal command-line interface for SQL databases'
arch=('i686' 'x86_64' 'armv6h' 'armv7h' 'aarch64')
url="https://usql.app"
_repo="https://github.com/xo/usql"
license=('MIT')
depends=('glibc' 'libgcc' 'libstdc++')
makedepends=('go')
optdepends=('unixodbc: open databases through ODBC')
source=("$pkgname-$pkgver.tar.gz::$_repo/archive/v$pkgver.tar.gz")
sha256sums=('8cf1289f427268031e41a5c8ba6a3d843b0a26fc8f6da346f59e9531323c2a83')

build() {
    cd $pkgname-$pkgver

    export CGO_CPPFLAGS="${CPPFLAGS}"
    export CGO_CFLAGS="${CFLAGS}"
    export CGO_CXXFLAGS="${CXXFLAGS}"
    export CGO_LDFLAGS="${LDFLAGS}"

    go build \
        -tags="$(./build.sh -T)" \
        -trimpath \
        -buildmode=pie \
        -mod=readonly \
        -modcacherw \
        -ldflags="-linkmode=external
                  -X github.com/xo/usql/text.CommandName=$pkgname
                  -X github.com/xo/usql/text.CommandVersion=$pkgver" \
        -o $pkgname

    # usql writes its own man pages
    ./$pkgname __docs man > usql.1
    ./$pkgname __docs usql-commands > usql-commands.1
    ./$pkgname __docs usqlrc > usqlrc.5
}

check() {
    cd $pkgname-$pkgver
    ./$pkgname --version
}

package() {
    cd $pkgname-$pkgver
    install -Dm755 $pkgname -t "$pkgdir/usr/bin"
    install -Dm644 README.md -t "$pkgdir/usr/share/doc/$pkgname"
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
