package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/wgzhao/lingbox/internal/qrcode"
	"github.com/wgzhao/lingbox/internal/qrdecode"
)

var qrCmd = &cobra.Command{
	Use:     "qr",
	Aliases: []string{"qrcode"},
	Short:   "QR code generation and decoding",
	Long: `Generate QR code images (PNG, JPG, GIF) from text or decode text payloads
from existing QR code images.

Subcommands:
  encode   Generate a QR code image from text
  decode   Decode a QR code image from a file or stdin`,
	Example: `  lingbox qr encode "https://example.com"
  lingbox qr encode "Hello World" -o mycode.png -s 500
  lingbox qr decode qrcode.png
  cat qrcode.png | lingbox qr decode`,
}

var qrEncodeCmd = &cobra.Command{
	Use:     "encode <text>",
	Aliases: []string{"gen", "e"},
	Short:   "Generate a QR code image from text",
	Long:    `Generate QR codes as PNG, JPG, or GIF images from text input.`,
	Args:    cobra.ExactArgs(1),
	Example: `  lingbox qr encode "https://example.com"
  lingbox qr encode "Hello World" -o mycode.png -s 500
  lingbox qr encode "Test" -o mycode.jpg -f JPG`,
	Run: func(cmd *cobra.Command, args []string) {
		text := args[0]
		output, _ := cmd.Flags().GetString("output")
		size, _ := cmd.Flags().GetInt("size")
		format, _ := cmd.Flags().GetString("format")

		if err := qrcode.Generate(text, output, size, format); err != nil {
			fmt.Fprintf(cmd.OutOrStderr(), "Error generating QR code: %v\n", err)
			return
		}
		fmt.Fprintf(cmd.OutOrStdout(), "QR code generated successfully: %s\n", output)
	},
}

var qrDecodeCmd = &cobra.Command{
	Use:     "decode [image]",
	Aliases: []string{"dec", "d", "read"},
	Short:   "Decode a QR code image",
	Long: `Extract the text payload from a QR code image.

Reads PNG, JPEG, or GIF from a file or stdin and prints the decoded text.`,
	Example: `  lingbox qr decode qrcode.png
  lingbox qr decode screenshot.jpg
  cat qrcode.png | lingbox qr decode`,
	Args: cobra.MaximumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		asJSON, _ := cmd.Flags().GetBool("json")

		var (
			result qrdecode.Result
			err    error
		)
		if len(args) == 1 {
			result, err = qrdecode.DecodeFile(args[0])
		} else {
			data, readErr := readStdin()
			if readErr != nil {
				err = readErr
			} else if data == nil {
				err = fmt.Errorf("no image: pass a file or pipe image data on stdin")
			} else {
				result, err = qrdecode.DecodeBytes(data)
			}
		}
		if err != nil {
			if asJSON {
				_ = writeErrorResult(cmd.OutOrStdout(), "qr decode", err)
				return
			}
			fmt.Fprintf(cmd.OutOrStderr(), "Error: %v\n", err)
			return
		}

		if asJSON {
			extra := struct {
				Format string `json:"format"`
			}{Format: result.Format}
			_ = writeResult(cmd.OutOrStdout(), "qr decode", result.Text, result.Text, extra)
			return
		}

		fmt.Fprintln(cmd.OutOrStdout(), result.Text)
	},
}

func init() {
	qrEncodeCmd.Flags().StringP("output", "o", "qrcode.png", "Output file path (default: qrcode.png)")
	qrEncodeCmd.Flags().IntP("size", "s", 300, "Size of the QR code in pixels (default: 300)")
	qrEncodeCmd.Flags().StringP("format", "f", "PNG", "Image format: PNG, JPG, GIF (default: PNG)")

	qrDecodeCmd.Flags().Bool("json", false, "Output a machine-readable JSON result envelope")

	qrCmd.AddCommand(qrEncodeCmd)
	qrCmd.AddCommand(qrDecodeCmd)
	rootCmd.AddCommand(qrCmd)
}
