# ASCII Art Decoder/Encoder

Art Decoder is a Go-based web server application that encodes and decodes text-based art using custom functions. It provides an HTTP server for handling encoding and decoding requests.

## Features

- Decode and encode text-based art using custom transformation functions.
- Simple and efficient processing via an HTTP server.
- Easy-to-use web interface with buttons for encoding, decoding, resetting, and viewing previous results.

## Installation

1. Clone the repository:
   ```bash
   git clone https://gitea.koodsisu.fi/joelmakela/art.git
   ```
2. Navigate to the project directory:
   ```bash
   cd art
   ```

## Usage

### Running the Server

To start the Art Decoder server, navigate to the `art/artServer` directory in your terminal and run the following command:

```bash
go run . 
```
The server will start and be accessible at `http://localhost:8080`.

## Example Usage

### Using the Web Interface

1. Open your browser and go to http://localhost:8080.

2. You can either:

- Upload a file: Use the file input to upload a text file containing art.
- Enter text manually: Use the textarea to input your art directly.

3. Choose an action:

- Decode: Decodes the input (file or text) into readable art.
- Encode: Encodes the input (file or text) into transformed art.
- Reset: Clears the form and results.
- Previous: Displays the result of the last successful decode or encode operation.

## Example Input and Output

### Input (Encoded Art):
```
[8  ]@|\[2 @]
[7  ]-[2  ][4 @]
[6  ]/7[3  ][4 @]
[5  ]/[4  ][6 @]
[5  ]\-' '[8 @]`-[15 _]
[6  ]-[9 @][13  ]/[4  ]\
 [7 _]/[4  ]/_[7  ][6 _]/[6  ]|[10 _]-
/,[10 _]/[2  ]`-.[3 _]/,[13 _][10 -]_) 
```
### Output (Decoded Art):
```
        @|\@@
       -  @@@@
      /7   @@@@
     /    @@@@@@
     \-' @@@@@@@@`-_______________
      -@@@@@@@@@             /    \
 _______/    /_       ______/      |__________-
/,__________/  `-.___/,_____________----------_) 
```

---

Happy decoding and encoding!  



