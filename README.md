# File Sharing System based on TCP

**NOTE:** This project is developed just for educational purposes, and its goals are:

- to get a basic insight of how **Upload Servers** and **Download Managers** work under the hood
- to deal with the challenges of **streaming large files over unreliable networks** and handling real-world **file-transferring operations** like:
    - streaming a large size file **without loading the whole bytes of the file** into server's memory
    - **pausing** the process of transferring/receiving a file, **without losing current state**
    - **resuming** the transferring/receiving process, **from the state where the process stopped before**
    - handling various **network failure scenarios** (interruption, disconnection, etc.)
    - and other related challenges...

### content

- [Main Components of the System and Directory Layout](#main-components-of-the-system-and-directory-layout)
- [CFTP (custom pseudo-FTP protocol) Overview](#cftp-custom-pseudo-ftp-protocol-overview) (Fields, Visualization, List of **Request Commands** and **Response Types**)
- Transfer Cycle (will be added after implementation)
- Setup and Test (will be added after completion)

<br>

## Main Components of the System and Directory Layout

- **Upload Server:** a TCP based server, includes components and handlers to serve the requests of a downloader engine
- **Downloader Engine:** provides some CLI tools to manage downloading files and to send various download requests (start, pause, resume) to an upload server
- **CFTP (custom pseudo-FTP protocol):** a simple binary protocol, designed to simplify and structure the communication between Upload Server and Downloader Engine

### Directory Layout:

```sh
.
├── cmd/main.go         # system entry point & primary CLI tools setup
├── config/config.go    # load and init configurations
├── internal/
│   ├── downloader/     # Downloader Engin components
│   ├── protocol/       # CFTP implementation (simple & customized binary protocol)
│   ├── state_store/    # sqlite utils to store the state of downloads
│   └── uploader/       # Upload Server components
├── tests/              # ...
├── config.sample.yml   # system configuration sample (guide for config.yml)
└── ...
```

<br>

## CFTP (custom pseudo-FTP protocol) Overview

[source code reference](./internal/protocol/protocol.go)

**CFTP** is a simple binary protocol, designed specifically for this **File-Sharing-System** (to structure communication between Downloader Engine and Uploader Server)

It has a hybrid framing format (a combinations of **Fixed-Sized** and **Length-Prefixed** framing)

- First **32 bytes** is always identical (**Fixed-sized**)
- Then, there are two **variable length** fields (`FileName` and `Payload`) with the lengths specified in the previous fields (**Length-Prefixed**)

### Visualization :

```text
  0   1   2   3   4   5   6   7     ← byte index
+───+───+───+───+───+───+───+───+
|     MAGIC     | V |Req|Rsp|FNL|  → 8 Bytes (4 bytes string + uint8 + uint8 + uint8 + uint8)
+───────────────────────────────+
|           FileSize            |  → 8 Bytes (uint64)
+───────────────────────────────+
|            Offset             |  → 8 Bytes (uint64)
+───────────────────────────────+
|          PayloadSize          |  → 8 Bytes (uint64)
+───────────────────────────────+  -------------------------> [first fixed 32 bytes]
|           FileName            |  → variable length (0-255 Bytes) (specified by `FileNameLength`)
.                               .
+───────────────────────────────+
|                               |
|            Payload            |  → variable length (specified by `PayloadSize`)
.                               .
+───────────────────────────────+

V: Version
Req: RequestCmd
Rsp: ResponseType
FNL: FileNameLength
```

### Protocol Fields :

| **Fields**       | Primary Type | Size (Bytes) | Bytes occupied (`index`) |
| ---------------- | ------------ | ------------ | ------------------------ |
| `MAGIC` = **"CFTP"** | string   | 4 | 1-4th (`[0:4]`) |
| `Version`        | uint8        | 1 | 5th (`[4]`) |
| `RequestCmd`     | uint8        | 1 | 6th (`[5]`) |
| `ResponseType`   | uint8        | 1 | 7th (`[6]`) |
| `FileNameLength` | uint8        | 1 | 8th (`[7]`) |
| `FileSize`       | uint64 (big endian) | 8 | 9-16th (`[8:16]`) |
| `Offset`         | uint64 (big endian) | 8 | 17-24th (`[16:24]`) |
| `PayloadSize`    | uint64 (big endian) | 8 | 25-32th (`[24:32]`) |
| `FileName`       | string       | variable-length (0-255 Bytes) | ... |
| `Payload`        | bytes        | variable-length | ... |

- `MAGIC`: protocol name
- `Version`: protocol version
- `RequestCmd`: specifies the command a Downloader-Engine asks an Upload-Server to run (see: [List of Request Commands + Descriptions](#list-of-request-commands-requestcmd--descriptions-))
- `ResponseType`: represents the type of the response, sent by an Upload-Server (received by a Downloader-Engine) (see: [List of Response Types (*ResponseType*) + Descriptions](#list-of-response-types-responsetype--descriptions-))
- `FileNameLength`: length of the `FileName` field
- `FileSize`: size of the file (is going to be transferred / is transferring / is requested to be downloaded)
- `Offset`: byte position (in the file content), to seek and resume transferring/downloading process from
- `PayloadSize`: size of the payload in a **CFTP frame** (length of the `Payload` field)
- `FileName`: name of the file (is going to be transferred / is transferring / is requested to be downloaded)
- `Payload`: payload (main content) of a **CFTP frame** (carries file content, or list of file entries)

### List of Request Commands (*RequestCmd*) + Descriptions :

- *`ListFilesReq`*: get list of available files to download
- *`StartDownloadReq`*: start downloading a file
- *`PauseDownloadReq`*: pause/stop downloading a file
- *`ResumeDownloadReq`*: resume downloading a (half-downloaded) file
- *`ReqNA`*: Request Command Not Applicable (used by **Uploader** in responses)

### List of Response Types (*ResponseType*) + Descriptions :

<!-- ToDo: add description later -->

- *`Ready`* : ...
- *`FilesList`* : ...
- *`FileContent`* : ...
- *`Done`* : ...
- *`ServerError`* : ...
- *`ClientError`* : ...
- *`RespNA`* : ResponseType Not Applicable (used by **Downloader** in requests)

<br>

## License

This project is licensed under the **MIT License**. See the [LICENSE File](./LICENSE) for more details.

<br>

**Developed by [hamidgh01](https://github.com/hamidgh01)**
