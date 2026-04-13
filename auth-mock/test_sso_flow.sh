#!/bin/bash
set -euo pipefail

BASE_URL="http://localhost:8080"
AUTH="Authorization: Basic $(echo -n 'sample-client:client-secret-123' | base64)"

echo "===== Step 1: ログイン（アクセストークン取得） ====="
LOGIN_RES=$(curl -s -X POST "$BASE_URL/authapi/auth/authenticate" \
  -H "$AUTH" \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": "000000000001",
    "authentication_type": "password",
    "password": "password123",
    "scope": "openid"
  }')
echo "$LOGIN_RES" | jq .

ACCESS_TOKEN=$(echo "$LOGIN_RES" | jq -r '.access_token')
if [ "$ACCESS_TOKEN" = "null" ] || [ -z "$ACCESS_TOKEN" ]; then
  echo "ERROR: アクセストークンの取得に失敗しました"
  exit 1
fi
echo "-> access_token: $ACCESS_TOKEN"
echo ""

echo "===== Step 2: ワンタイムトークン発行 ====="
ISSUE_RES=$(curl -s -X POST "$BASE_URL/authapi/auth/onetimetoken/issue" \
  -H "$AUTH" \
  -H "Content-Type: application/json" \
  -d "{
    \"response_type\": \"id_token token\",
    \"client_id\": \"sample-client\",
    \"forward_client_id\": \"sample-client\",
    \"token\": \"$ACCESS_TOKEN\",
    \"scope\": \"openid\"
  }")
echo "$ISSUE_RES" | jq .

OTT=$(echo "$ISSUE_RES" | jq -r '.token')
if [ "$OTT" = "null" ] || [ -z "$OTT" ]; then
  echo "ERROR: ワンタイムトークンの発行に失敗しました"
  exit 1
fi
echo "-> onetime_token: $OTT"
echo ""

echo "===== Step 3: ワンタイムトークン認証（SSO遷移） ====="
AUTH_RES=$(curl -s -X POST "$BASE_URL/authapi/auth/onetimetoken/authenticate" \
  -H "$AUTH" \
  -H "Content-Type: application/json" \
  -d "{
    \"authentication_type\": \"token\",
    \"token\": \"$OTT\",
    \"scope\": \"openid\"
  }")
echo "$AUTH_RES" | jq .

REFRESH_TOKEN=$(echo "$AUTH_RES" | jq -r '.refresh_token')
if [ "$REFRESH_TOKEN" = "null" ] || [ -z "$REFRESH_TOKEN" ]; then
  echo "ERROR: リフレッシュトークンの取得に失敗しました"
  exit 1
fi
echo "-> refresh_token: $REFRESH_TOKEN"
echo ""

echo "===== Step 4: アクセストークンのリフレッシュ ====="
REFRESH_RES=$(curl -s -X POST "$BASE_URL/authapi/auth/refreshtoken/refresh" \
  -H "$AUTH" \
  -H "Content-Type: application/json" \
  -d "{
    \"grant_type\": \"refresh_token\",
    \"refresh_token\": \"$REFRESH_TOKEN\",
    \"scope\": \"openid\"
  }")
echo "$REFRESH_RES" | jq .

NEW_ACCESS=$(echo "$REFRESH_RES" | jq -r '.access_token')
if [ "$NEW_ACCESS" = "null" ] || [ -z "$NEW_ACCESS" ]; then
  echo "ERROR: アクセストークンのリフレッシュに失敗しました"
  exit 1
fi
echo "-> new access_token: $NEW_ACCESS"
echo "-> new refresh_token: $(echo "$REFRESH_RES" | jq -r '.refresh_token')"
echo ""

echo "===== 完了 ====="
