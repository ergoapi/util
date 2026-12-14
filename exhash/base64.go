//  Copyright (c) 2021. The EFF Team Authors.
//
//  Licensed under the Apache License, Version 2.0 (the "License");
//  you may not use this file except in compliance with the License.
//  You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
//  Unless required by applicable law or agreed to in writing, software
//  distributed under the License is distributed on an "AS IS" BASIS,
//  See the License for the specific language governing permissions and
//  limitations under the License.

package exhash

import (
	b32 "encoding/base32"
	b64 "encoding/base64"
	"math/big"
	"slices"
	"strings"

	"github.com/ergoapi/util/common"

	"github.com/cockroachdb/errors"
)

// B64Encode base64编码
func B64Encode(data string) string {
	return b64.StdEncoding.EncodeToString([]byte(data))
}

// B64Decode base64解码
func B64Decode(data string) (string, error) {
	if data == "" {
		return "", errors.New("empty input")
	}
	ds, err := b64.StdEncoding.DecodeString(data)
	if err != nil {
		return "", errors.Wrap(err, "base64 decode failed")
	}
	return string(ds), nil
}

// B64EncodeBytes base64编码字节数组
func B64EncodeBytes(data []byte) string {
	return b64.StdEncoding.EncodeToString(data)
}

// B64DecodeBytes base64解码到字节数组
func B64DecodeBytes(data string) ([]byte, error) {
	if data == "" {
		return nil, errors.New("empty input")
	}
	return b64.StdEncoding.DecodeString(data)
}

// B58Encode base58编码
func B58Encode(data []byte) string {
	if len(data) == 0 {
		return ""
	}

	number := new(big.Int).SetBytes(data)
	base := big.NewInt(int64(len(common.Base58table)))
	var remainder big.Int
	result := make([]byte, 0, len(data)+len(data)/2+1)
	for number.Sign() > 0 {
		number.QuoRem(number, base, &remainder)
		result = append(result, common.Base58table[remainder.Int64()])
	}

	for _, value := range data {
		if value != 0 {
			break
		}
		result = append(result, '1')
	}

	slices.Reverse(result)
	return string(result)
}

// B58Decode base58解码
func B58Decode(data string) ([]byte, error) {
	if data == "" {
		return nil, errors.New("empty input")
	}

	digits := strings.TrimLeft(data, "1")
	leadingZeros := len(data) - len(digits)
	base := big.NewInt(int64(len(common.Base58table)))
	var number big.Int
	for pos := 0; pos < len(digits); pos++ {
		index := strings.IndexByte(common.Base58table, digits[pos])
		if index == -1 {
			return nil, errors.Errorf("invalid base58 character: %c", digits[pos])
		}
		number.Mul(&number, base)
		number.Add(&number, big.NewInt(int64(index)))
	}

	if leadingZeros == 0 {
		return number.Bytes(), nil
	}
	result := make([]byte, leadingZeros+(number.BitLen()+7)/8)
	return number.FillBytes(result), nil
}

// B58DecodeString base58解码到字符串
func B58DecodeString(data string) (string, error) {
	bytes, err := B58Decode(data)
	if err != nil {
		return "", err
	}
	return string(bytes), nil
}

// B32Encode base32编码
func B32Encode(data string) string {
	return b32.StdEncoding.EncodeToString([]byte(data))
}

// B32Decode base32解码
func B32Decode(data string) (string, error) {
	if data == "" {
		return "", errors.New("empty input")
	}
	ds, err := b32.StdEncoding.DecodeString(data)
	if err != nil {
		return "", errors.Wrap(err, "base32 decode failed")
	}
	return string(ds), nil
}
