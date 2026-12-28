# The C Library of the Abelian Go SDK

## Native error handling

Every exported function returns a null pointer when argument decoding, an SDK
operation, or result encoding fails. Recoverable Go panics within the call also
return null. Callers must check for null before reading or freeing a result and
treat it as a failed operation, never as an empty successful protobuf message.

Successful results retain the existing C-allocated buffer: a four-byte native-endian
signed length followed by the protobuf payload. A zero-length successful payload
still has a non-null buffer. The caller frees each non-null result as before.
Recovery does not contain native-library aborts or fatal Go runtime failures.

With liboqs configured, run `go test -race ./abelian/lib` from the repository root
to check malformed inputs, core errors, panic containment, descriptor errors, and
root-seed counts, including the empty seed slots used by pseudonym accounts.
Rebuild and redistribute native libraries to deliver these changes to FFI consumers.

## Message and transaction APIs

Each function takes the serialized `<FunctionName>Args` from
[`core.proto`](resources/protobuf/core.proto) and returns a length-prefixed
`<FunctionName>Result`. Pass binary values directly, including full Abel addresses.

| Export | Contract |
| --- | --- |
| `ExtractPublicRandFromCoinAddress` | Takes the coin address from `GetCoinAddressFromCryptoAddress`. Legacy pre-MLP coin addresses have no public randomness. |
| `MessageSignatureSign` | Signs nonempty message bytes with the root seeds matching the full address. The address determines the network and privacy level. |
| `MessageSignatureVerify` | Check the decoded `valid` field. A failed verification returns `false` (an empty protobuf payload). A malformed request or a missing field returns NULL. |
| `GenerateUnsignedRawTxWithRing` | Builds a transaction request from ordered inputs with complete ring members, outputs, fee in neutrinos and optional memo. Decode displayed hex transaction and block IDs into 32 bytes without reversing them. |
| `GenerateSignedRawTxForCTAUT` | Pass a `GenerateRawTxDataArgs` in `transaction`, the network ID in `chainID` and the matching `autWitness`. Registration and re-registration use an empty witness. Mint, transfer and burn require the witness matching the script in the memo. |

Use the unsigned result's `data` as `serializedTxRequest`. Preserve input order
and include one entry in every root-seed array per input, including empty slots.
For ordinary ABEL transfers use `GenerateRawTxData`. Both signing functions
return full transaction bytes and a raw `txid`. Reverse the ID bytes before
hex encoding for display.

### Separate transfer authorizations

This flow supports PseudonymCT inputs with one ring member each and PseudonymCT
outputs. It works for ABEL and CTAUT transactions. Keep the root seeds on each
signer's device.

1. Call `PrepareAuthorizeTransferTx` with the unsigned `data` as
   `serializedTxRequest`. Keep the returned `serializedRawTxTemplate` unchanged.
   The template excludes witnesses, even if you supplied `autWitness` here.
2. Call `AuthorizeRawTransferTx` once per distinct input coin address. Pass the
   original request, the same template, the zero-based index of that address's
   first input in `signIdx`, and the signer's `chainID`, `spendKeyRootSeed`,
   `viewKeyRootSeed` and `detectorRootKey`. Each result pairs a public key with
   its signature.
3. Call `AssembleAuthorizedRawTransferTx` with the template and the decoded
   authorization results in `authorizations`, ordered by increasing `signIdx`.
   Supply the original `autWitness` for CTAUT mint, transfer or burn. Leave it
   empty for ordinary ABEL transfers, registration and re-registration.
   The result contains full transaction `data` and the raw `txid` as above.

Assembly does not verify the signatures against the spent outputs. The
[offline test](authorize_test.go) shows how to verify the assembled transaction
with the original ring members.

[![GitHub Release](https://img.shields.io/badge/Latest%20release-1.0.0-blue.svg)]()
[![Made with Java](https://img.shields.io/badge/Powered%20by-Go-lightblue.svg)](https://www.java.com)
[![License: MIT](https://img.shields.io/badge/License-MIT-orange.svg)](https://opensource.org/licenses/MIT)

A dynamic library that wraps the Abelian Go SDK for use in programming languages other than Go.

It contains a set of functions that can be used to interact with the Abelian Blockchain.
The library can be used in any programming language (other than Go) that supports C bindings.
For Go, it is recommended to use the [Abelian Go SDK](https://github.com/pqabelian/abel-sdk-go) directly.

## 1. Install dependencies

### 1.1. Install Go

Go version 1.11 or higher is required. Please refer to [the official Go installation guide](https://go.dev/doc/install)
for details.

### 1.2. Install build tools

For Linux:

```shell
sudo apt install astyle cmake gcc ninja-build  pkg-config libssl-dev python3-pytest python3-pytest-xdist unzip xsltproc doxygen graphviz python3-yaml
```

For macOS:

```shell
brew install cmake ninja openssl@1.1 wget doxygen graphviz astyle pkg-config && pip3 install pytest pytest-xdist pyyaml
```

## 2. Build the library

To build the library, clone the repository and run `make` in the root directory of the repository.
To clear the build files, run `make clean`.

If the build is successful, the dynamic library file will be created in the `build` directory.
On Linux, the filename will be `libabelsdk.so` and on macOS, the filename will be `libabelsdk.dylib`.

The C header file `libabelsdk.h` will also be created in the `build` directory. This file contains the function
definitions of the library.

## 3. Use the library

The library can be used in any programming language that supports C bindings.

Note that when building the SDK library, the OpenSSL library is linked statically on macOS and dynamically on Linux.
Therefore, to run an application using the SDK library on another machine, it is required to have the OpenSSL library
installed on Linux while it is not required on macOS.

As the library uses [Protocol Buffers](https://protobuf.dev/) as the serialization format, you will need to generate the
corresponding code for your language using the protocol buffer compiler.
The definition files (`*.proto`) are located in the `resources/protobuf` directory.

You may refer to the [Abelian Java SDK](https://github.com/pqabelian/abelian-sdk-java-v2) as a concrete example of using
the library in real applications.
