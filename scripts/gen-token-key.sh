#!/usr/bin/env sh
# 生成 identity 用于 RS256 签发 access_token 的 RSA 私钥（PKCS #8, 2048 位）
# 用法: ./scripts/gen-token-key.sh [输出路径]，默认输出到 deploy/secrets/identity-token.pem
# 私钥已被 .gitignore 忽略，禁止提交
set -eu

out="${1:-deploy/secrets/identity-token.pem}"
if [ -e "$out" ]; then
  echo "$out already exists, refusing to overwrite" >&2
  exit 1
fi

mkdir -p "$(dirname "$out")"
umask 077
openssl genpkey -algorithm RSA -pkeyopt rsa_keygen_bits:2048 -out "$out"
echo "private key written to $out"
