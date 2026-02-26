package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/nduka-junior/broadcast-server/utils"
)

// Define flags as package-level variables
var (
	port   int

)
var broadcastServerStartCmd = &cobra.Command{ 
	 Use:   "broadcast-server start [flags]",
    Short: "Copy file from source to destination",
	Run:   func(cmd *cobra.Command, args []string){
		fmt.Printf("Starting broadcast server on port %d\n", port)
		 		utils.Server(port)
	},
}
var broadcastServerConnectCmd = &cobra.Command{ 
	 Use:   "broadcast-server connect [flags]",
    Short: "Copy file from source to destination",
	Run:   func(cmd *cobra.Command, args []string){
		fmt.Printf("%d\n", port)
		utils.Client(port)
	},
}

func init(){
	broadcastServerConnectCmd.Flags().IntVarP(&port, "port", "p", 8080, "Port for the server to listen on")
		broadcastServerStartCmd.Flags().IntVarP(&port, "port", "p", 8080, "Port for the server to listen on")
}
func Execute() {
	if err := broadcastServerStartCmd.Execute(); err !=nil {
		fmt.Println(err)
	}
	if err := broadcastServerConnectCmd.Execute(); err !=nil {
		fmt.Println(err)
	}
}