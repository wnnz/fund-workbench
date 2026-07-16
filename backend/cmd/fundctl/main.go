package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"os"
	"strings"

	"fundanalysis/backend/internal/config"
	"fundanalysis/backend/internal/database"
	"fundanalysis/backend/internal/security"
	"fundanalysis/backend/internal/service"
	"fundanalysis/backend/internal/store"
	"golang.org/x/term"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	cfg, err := config.Load()
	fatal(err)
	db, err := database.Open(context.Background(), cfg.DatabaseURL)
	fatal(err)
	defer db.Close()
	fatal(database.Migrate(context.Background(), db))
	st := store.New(db)
	switch os.Args[1] {
	case "migrate":
		fmt.Println("数据库迁移已完成")
	case "create-admin":
		createAdmin(st, os.Args[2:])
	case "seed-demo":
		seedDemo(st, os.Args[2:])
	default:
		usage()
		os.Exit(2)
	}
}

func seedDemo(st *store.Store, args []string) {
	flags := flag.NewFlagSet("seed-demo", flag.ExitOnError)
	password := flags.String("admin-password", "FundDemo!2026", "演示管理员密码")
	_ = flags.Parse(args)
	if _, err := st.GetUserByUsername(context.Background(), "admin"); err != nil {
		hash, hashErr := security.HashPassword(*password)
		fatal(hashErr)
		_, createErr := st.CreateUser(context.Background(), "admin", "演示管理员", hash, "admin")
		fatal(createErr)
	}
	fatal(service.SeedDemo(context.Background(), st))
	fmt.Println("演示基金和管理员已写入；仅用于本地验收")
}
func createAdmin(st *store.Store, args []string) {
	flags := flag.NewFlagSet("create-admin", flag.ExitOnError)
	username := flags.String("username", "admin", "用户名")
	display := flags.String("display-name", "系统管理员", "显示名称")
	password := flags.String("password", "", "密码（建议省略并安全输入）")
	_ = flags.Parse(args)
	if *password == "" {
		fmt.Print("管理员密码（至少10位）: ")
		raw, err := term.ReadPassword(int(os.Stdin.Fd()))
		fmt.Println()
		fatal(err)
		*password = string(raw)
	}
	hash, err := security.HashPassword(*password)
	fatal(err)
	user, err := st.CreateUser(context.Background(), strings.TrimSpace(*username), strings.TrimSpace(*display), hash, "admin")
	fatal(err)
	fmt.Printf("管理员 %s 已创建（ID %s）\n", user.Username, user.ID)
}
func fatal(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "错误:", err)
		os.Exit(1)
	}
}
func usage() {
	writer := bufio.NewWriter(os.Stderr)
	defer writer.Flush()
	fmt.Fprintln(writer, "用法: fundctl migrate | fundctl create-admin [参数] | fundctl seed-demo [--admin-password 密码]")
}
