package main

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"math/rand"
	"net"
	"os"
	"runtime"
	"strconv"
	"time"
)

// 78 78 11 01 07 52 53 36 78 90 02 42 70 00 32 01 00 05 12 79 0D 0A
const (
	loginmsg     = "01075253367890024270003201"
	heartbeatmsg = "23C00122040001"
	gps22msg     = "221607160F1000CF0225E03F0BD723182C149701CC0075C3009333010000"
	//       "787822221607160F1000CF0225E03F0BD723182C149701CC0075C300933301000002A5F0860D0A"
	jmimeisfile = "imeis.txt"
)

var KKSDEST = ""
var HEAD = []byte{0x78, 0x78}
var TAIL = []byte{0x0D, 0x0A}
var IMEIp8 = "35985708"
var IMEI = []string{
	"0" + "862798050224241", "0" + "365236542101205", "0" + "862798050223425", "0" + "862798050250642",
	"0" + "862798050247804", "0" + "862798050251129", "0" + "862798050252473", "0" + "862798050251194",
	"0" + "862798050252309", "0" + "862798050252275", "0" + "862798050252762", "0" + "862798050252366",
	"0" + "862798051544241", "0" + "862798051508477", "0" + "862798051516819", "0" + "862798051516801",
	"0" + "862798051511034", "0" + "862798051544100", "0" + "862798051516256", "0" + "862798051517247",
	"0" + "862798051544068", "0" + "862798051147177", "0" + "862798051141188", "0" + "862798051529945",
	"0" + "862798051536023", "0" + "862798051542427", "0" + "862798051542419", "0" + "862798051524672",
	"0" + "862798051529879", "0" + "862798051530117", "0" + "862798051525646", "0" + "862798051527717"}
var defaultLetters = []rune("ABCDEF0123456789")
var defaultDigits = []rune("0123456789")

func main() {
	// main.exe ip port threads file/rand
	fmt.Printf("参数个数: %d\n", len(os.Args))

	if len(os.Args) != 5 {
		fmt.Println("Error parameters")
		os.Exit(-1)
	}

	KKSDEST = os.Args[1] + ":" + os.Args[2]
	fmt.Printf("Dest: " + KKSDEST + "\n")

	threadspercpu, err := strconv.Atoi(os.Args[3]) //单核线程数
	checkError("Atoi", err)
	maxth := getGOMAXPROCS() * threadspercpu
	fmt.Printf("GOMAXPROCS %d\n", maxth)

	// file: 从imeis.txt文件里随机获取某一行的数据作为IMEI
	// rand: 以IMEIp9为头部，后续部分随机生成，来得到IMEI
	imeiMethod := os.Args[4]

	var imeiLines []string
	var imeicount int
	if imeiMethod == "file" {
		readFile, err := os.Open(jmimeisfile)
		if err != nil {
			fmt.Println(err)
		}
		fileScanner := bufio.NewScanner(readFile)
		fileScanner.Split(bufio.ScanLines)

		for fileScanner.Scan() {
			imeiLines = append(imeiLines, fileScanner.Text())
		}
		readFile.Close()
		// for _, line := range fileLines {
		//     fmt.Println(line)
		// }
		imeicount = len(imeiLines)
		fmt.Printf("IMEI Count: %d\n", imeicount)
	}

	for i := 0; i < maxth-1; i++ {
		if imeiMethod == "rand" {
			imei16 := "0" + getIMEI15(IMEIp8+RandomDecString(6))
			// fmt.Println(imei16)
			go gotoserver(imei16)
		} else {
			rand.NewSource(time.Now().UnixNano())
			ln := rand.Intn(imeicount)
			// fmt.Println(imeiLines[ln])
			go gotoserver(imeiLines[ln])
		}

		fmt.Printf(".")
	}

	// go ccc()

	// // gotoserver(IMEIp9 + RandomDecString(7))
	// rand.NewSource(time.Now().UnixNano())
	// ln := rand.Intn(imeicount)
	// // fmt.Println(imeiLines[ln])
	// go gotoserver(imeiLines[ln])
	fmt.Printf(".")

	time.Sleep(time.Second * 7)
}

// func ccc() {
// 	conn, err := net.Dial("tcp", KKSDEST)
// 	checkError("Conn", err)
// 	fmt.Printf("x\n")
// 	conn.Close()
// }

// eu-gps.heytrack.com [8.209.74.197]
// hk-gps.heytrack.com [8.218.8.161]
// gpsdev-us.tracksolidpro.com us-gps.heytrack.com [47.90.253.36]
// gpsdev-hk.tracksolidpro.com gpsdev.tracksolid.com gpsdev.tracksolidpro.com [47.243.51.117]
// gpsdev-eu.tracksolidpro.com eu-gps.heytrack.com [8.209.74.197]

func gotoserver(imeistr string) {
	fmt.Printf(imeistr + "\n")
	conn, err := net.Dial("tcp", KKSDEST)
	checkError("Conn", err)
	fmt.Printf("c")

	var sn uint16 = 0x0001

	h_loginmsg := generatePackage(changeIMEI(loginmsg, imeistr), sn)
	// fmt.Printf("%x\n", h_loginmsg)
	_, err = conn.Write([]byte(h_loginmsg))
	checkError("Send Login", err)

	// 从服务端接收回复消息
	var buf [1024]byte
	_, err = conn.Read(buf[:])
	checkError("Ack Login", err)
	fmt.Printf("l")

	for {
		sn++
		h_heartbeatmsg := generatePackage(heartbeatmsg, sn)
		_, err = conn.Write([]byte(h_heartbeatmsg))
		checkError("Send Heartbeat", err)
		// 从服务端接收回复消息
		var buf [1024]byte
		//n, err := conn.Read(buf[:])
		_, err := conn.Read(buf[:])
		checkError("Ack Heartbeat", err)
		//fmt.Printf("RECVMSG %X\n", buf[:n])
		fmt.Printf("h")

		//time.Sleep(1 * time.Second)

		sn++
		h_gps22msg := generatePackage(fill_gps22(gps22msg), sn)
		_, err = conn.Write([]byte(h_gps22msg))
		checkError("Send GPS", err)
		fmt.Printf("g")

		//time.Sleep(1 * time.Second)
	}
	//conn.Close()
}

func getGOMAXPROCS() int {
	n := runtime.NumCPU()        // 获取机器的CPU核心数
	return runtime.GOMAXPROCS(n) // 参数为零时用于获取给GOMAXPROCS设置的值
}

func changeIMEI(_loginmsg string, _imei string) string {
	return _loginmsg[0:2] + _imei[:16] + _loginmsg[18:]
}

func fill_gps22(_gps22msg string) string {
	return _gps22msg[0:2] + RandomHexString(58)
	//	return _gps22msg
}

// RandomHexString returns a random HEX string with a fixed length
func RandomHexString(n int, allowedChars ...[]rune) string {
	var letters []rune

	if len(allowedChars) == 0 {
		letters = defaultLetters
	} else {
		letters = allowedChars[0]
	}

	b := make([]rune, n)
	for i := range b {
		b[i] = letters[rand.Intn(len(letters))]
	}

	return string(b)
}

// RandomHexString returns a random HECIMAL string with a fixed length
func RandomDecString(n int, allowedChars ...[]rune) string {
	var letters []rune

	if len(allowedChars) == 0 {
		letters = defaultDigits
	} else {
		letters = allowedChars[0]
	}

	b := make([]rune, n)
	for i := range b {
		b[i] = letters[rand.Intn(len(letters))]
	}

	return string(b)
}

func checkError(str string, err error) {
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s error: %s", str, err.Error())
		os.Exit(1)
	}
}

func generatePackage(msg string, sn uint16) []byte {
	_msg, _ := hex.DecodeString(msg)

	b_sn := make([]byte, 2)
	binary.BigEndian.PutUint16(b_sn, sn)
	_msg_sn := BytesCombine3(_msg, b_sn)

	//	uint8(len(_msg_sn)+2)
	b_len := make([]byte, 1)
	b_len[0] = uint8(len(_msg_sn) + 2)
	_len_msg_sn := BytesCombine3(b_len, _msg_sn)

	crc_msg := CheckSum(_len_msg_sn)
	crc := make([]byte, 2)
	binary.BigEndian.PutUint16(crc, crc_msg)

	var full_loginmsg = BytesCombine3(HEAD, _len_msg_sn, crc, TAIL)

	return full_loginmsg
}

func BytesCombine3(pBytes ...[]byte) []byte {
	var buffer bytes.Buffer
	for index := 0; index < len(pBytes); index++ {
		buffer.Write(pBytes[index])
	}
	return buffer.Bytes()
}

func getIMEI15(imei14 string) string {
	imei15 := imei14 + strconv.Itoa(calculateCheckDigit(imei14))

	return imei15
}

func calculateCheckDigit(prefix string) int {
	var total, sum1, sum2 int
	n := len(prefix)
	for i := 0; i < n; i++ {
		num, _ := strconv.Atoi(string(prefix[i]))
		// 奇数
		if i%2 == 0 {
			sum1 += num
		} else { // 偶数
			tmp := num * 2
			if tmp < 10 {
				sum2 += tmp
			} else {
				sum2 = sum2 + tmp + 1 - 10
			}
		}
	}
	total = sum1 + sum2
	if total%10 == 0 {
		return 0
	} else {
		return 10 - (total % 10)
	}
}

var MbTable = []uint16{
	0x0000, 0x1189, 0x2312, 0x329B, 0x4624, 0x57AD, 0x6536, 0x74BF,
	0x8C48, 0x9DC1, 0xAF5A, 0xBED3, 0xCA6C, 0xDBE5, 0xE97E, 0xF8F7,
	0x1081, 0x0108, 0x3393, 0x221A, 0x56A5, 0x472C, 0x75B7, 0x643E,
	0x9CC9, 0x8D40, 0xBFDB, 0xAE52, 0xDAED, 0xCB64, 0xF9FF, 0xE876,
	0x2102, 0x308B, 0x0210, 0x1399, 0x6726, 0x76AF, 0x4434, 0x55BD,
	0xAD4A, 0xBCC3, 0x8E58, 0x9FD1, 0xEB6E, 0xFAE7, 0xC87C, 0xD9F5,
	0x3183, 0x200A, 0x1291, 0x0318, 0x77A7, 0x662E, 0x54B5, 0x453C,
	0xBDCB, 0xAC42, 0x9ED9, 0x8F50, 0xFBEF, 0xEA66, 0xD8FD, 0xC974,
	0x4204, 0x538D, 0x6116, 0x709F, 0x0420, 0x15A9, 0x2732, 0x36BB,
	0xCE4C, 0xDFC5, 0xED5E, 0xFCD7, 0x8868, 0x99E1, 0xAB7A, 0xBAF3,
	0x5285, 0x430C, 0x7197, 0x601E, 0x14A1, 0x0528, 0x37B3, 0x263A,
	0xDECD, 0xCF44, 0xFDDF, 0xEC56, 0x98E9, 0x8960, 0xBBFB, 0xAA72,
	0x6306, 0x728F, 0x4014, 0x519D, 0x2522, 0x34AB, 0x0630, 0x17B9,
	0xEF4E, 0xFEC7, 0xCC5C, 0xDDD5, 0xA96A, 0xB8E3, 0x8A78, 0x9BF1,
	0x7387, 0x620E, 0x5095, 0x411C, 0x35A3, 0x242A, 0x16B1, 0x0738,
	0xFFCF, 0xEE46, 0xDCDD, 0xCD54, 0xB9EB, 0xA862, 0x9AF9, 0x8B70,
	0x8408, 0x9581, 0xA71A, 0xB693, 0xC22C, 0xD3A5, 0xE13E, 0xF0B7,
	0x0840, 0x19C9, 0x2B52, 0x3ADB, 0x4E64, 0x5FED, 0x6D76, 0x7CFF,
	0x9489, 0x8500, 0xB79B, 0xA612, 0xD2AD, 0xC324, 0xF1BF, 0xE036,
	0x18C1, 0x0948, 0x3BD3, 0x2A5A, 0x5EE5, 0x4F6C, 0x7DF7, 0x6C7E,
	0xA50A, 0xB483, 0x8618, 0x9791, 0xE32E, 0xF2A7, 0xC03C, 0xD1B5,
	0x2942, 0x38CB, 0x0A50, 0x1BD9, 0x6F66, 0x7EEF, 0x4C74, 0x5DFD,
	0xB58B, 0xA402, 0x9699, 0x8710, 0xF3AF, 0xE226, 0xD0BD, 0xC134,
	0x39C3, 0x284A, 0x1AD1, 0x0B58, 0x7FE7, 0x6E6E, 0x5CF5, 0x4D7C,
	0xC60C, 0xD785, 0xE51E, 0xF497, 0x8028, 0x91A1, 0xA33A, 0xB2B3,
	0x4A44, 0x5BCD, 0x6956, 0x78DF, 0x0C60, 0x1DE9, 0x2F72, 0x3EFB,
	0xD68D, 0xC704, 0xF59F, 0xE416, 0x90A9, 0x8120, 0xB3BB, 0xA232,
	0x5AC5, 0x4B4C, 0x79D7, 0x685E, 0x1CE1, 0x0D68, 0x3FF3, 0x2E7A,
	0xE70E, 0xF687, 0xC41C, 0xD595, 0xA12A, 0xB0A3, 0x8238, 0x93B1,
	0x6B46, 0x7ACF, 0x4854, 0x59DD, 0x2D62, 0x3CEB, 0x0E70, 0x1FF9,
	0xF78F, 0xE606, 0xD49D, 0xC514, 0xB1AB, 0xA022, 0x92B9, 0x8330,
	0x7BC7, 0x6A4E, 0x58D5, 0x495C, 0x3DE3, 0x2C6A, 0x1EF1, 0x0F78}

func CheckSum(data []byte) uint16 {
	var fcs uint16 = 0xffff // 初始化
	l := len(data)
	for i := 0; i < l; i++ {
		fcs = (fcs >> 8) ^ MbTable[(fcs^uint16(data[i]))&0xff]
	}
	return ^fcs
}
