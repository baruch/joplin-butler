package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
	"path"
	"io"

	"github.com/Garoth/joplin-butler/endpoints"
	"github.com/Garoth/joplin-butler/types"
	"github.com/Garoth/joplin-butler/utils"
)

func main() {
	log.SetFlags(log.Ltime | log.Lmsgprefix)
	log.SetPrefix("> ")

	// Handle the global -q/--quiet flag before anything logs (e.g. Auth()).
	os.Args = applyQuietFlag(os.Args)

	authSet := flag.NewFlagSet("auth", flag.ExitOnError)
	createSet := flag.NewFlagSet("create", flag.ExitOnError)
	createBody := createSet.String("body", "", "For notes, the markdown body")
	createHTMLBody := createSet.String("body_html", "", "For notes, the html body")
	createParent := createSet.String("parent", "", "Item ParentID. For notes, use notebook/folder ID")

	editSet := flag.NewFlagSet("edit", flag.ExitOnError)
	editTitle := editSet.String("title", "", "New title")
	editBody := editSet.String("body", "", "For notes, the markdown body")
	editHTMLBody := editSet.String("body_html", "", "For notes, the html body")
	editParent := editSet.String("parent", "", "Item ParentID. For notes, use notebook/folder ID")

	if len(os.Args) < 2 {
		printHelp()
		os.Exit(1)
	}

	if err := endpoints.Auth(); err != nil {
		log.Fatalln("ERR:", err)
	}

	switch os.Args[1] {
	case "auth":
		authSet.Parse(os.Args[2:])
		os.Exit(0)

	case "get":
		itemTypeID, itemName, _, err := parseItemTypeAndName(os.Args)
		if err != nil  {
			log.Fatalln("ERR:", err)
		}

		if itemTypeID == types.ItemTypeNote  && itemName == "" {
			items, err := listNotes()
			if err != nil {
				log.Fatalln("ERR:", err)
			}
			fmt.Println(items)
		} else if itemTypeID == types.ItemTypeNote  && itemName != "" {
			notesStr, err := utils.GetPath("notes/" + itemName +
			"?fields=id,title,parent_id,created_time,updated_time,source,body")
			if err != nil {
				log.Fatalln("ERR:", err)
			}
			var note types.Note
			err = json.Unmarshal([]byte(notesStr), &note)
			if err != nil {
				log.Fatalln("ERR:", err)
			}
			fmt.Println(note.DetailedString())
		} else if itemTypeID == types.ItemTypeFolder && itemName != ""{
			foldersStr, err := utils.GetPath("folders/" + itemName +
			"?fields=id,title,created_time,updated_time,user_created_time," +
			"user_updated_time,encryption_cipher_text,encryption_applied," +
			"parent_id,is_shared,share_id,master_key_id,icon")

			if err != nil {
				log.Fatalln("ERR:", err)
			}
			var folder types.Folder
			err = json.Unmarshal([]byte(foldersStr), &folder)
			if err != nil {
				log.Fatalln("ERR:", err)
			}
			fmt.Println(folder.DetailedString())
		} else {
			items, err := queryItemType(itemTypeID, itemName)
			if err != nil {
				log.Fatalln("ERR:", err)
			}
			fmt.Println(items)
		}

	case "create":
		itemTypeID, itemName, remArgs, err := parseItemTypeAndName(os.Args)
		if err != nil  {
			log.Fatalln("ERR:", err)
		}
		if itemName == "" {
			log.Fatalln("ERR: create requires another argument")
		}
		createSet.Parse(remArgs)

		switch itemTypeID {
		case types.ItemTypeNote:
			data := types.Note{
				Title:    itemName,
				ParentID: *createParent,
				Body: *createBody,
				BodyHTML: *createHTMLBody,
			}

			// Standard input handling
			bodyBytes, err := io.ReadAll(os.Stdin)
			if err != nil {
				log.Fatalln("ERR: could not read from standard input")
			}
			// TODO:lung:2023-04-14 missing a flag to switch stdin input mode
			// from markdown to html or other formats
			if len(bodyBytes) > 0 {
				data.Body = string(bodyBytes)
			}

			dataJson, err := json.Marshal(&data)
			if err != nil {
				log.Fatalln("ERR: marshaling note body:", err)
			}

			res, err := utils.PostPath("notes", string(dataJson))
			err = types.CheckError(res, err)
			if err != nil {
				log.Fatalln("ERR:", err)
			}
			note := &types.Note{}
			err = json.Unmarshal([]byte(res), note)
			if err != nil  {
				log.Fatalln("ERR:", err)
			}
			fmt.Println(note.DetailedString())

		case types.ItemTypeResource:
			filename := path.Base(itemName)
			res, err := utils.FileFormPath("resources", filename, itemName)
			err = types.CheckError(res, err)
			if err != nil {
				log.Fatalln("ERR:", err)
			}
			resource := &types.Resource{}
			err = json.Unmarshal([]byte(res), resource)
			if err != nil  {
				log.Fatalln("ERR:", err)
			}
			fmt.Println(resource.DetailedString())

		default:
			endpoint := itemTypeID.String() + "s"
			payload := map[string]string{"title": itemName}
			if *createParent != "" {
				payload["parent_id"] = *createParent
			}
			payloadJson, err := json.Marshal(payload)
			if err != nil {
				log.Fatalln("ERR: marshaling create body:", err)
			}
			res, err := utils.PostPath(endpoint, string(payloadJson))
			err = types.CheckError(res, err)
			if err != nil {
				log.Fatalln("ERR:", err)
			}
			item := &types.ItemInfo{}
			err = json.Unmarshal([]byte(res), item)
			if err != nil  {
				log.Fatalln("ERR:", err)
			}
			log.Printf("Successfully created '%s/%s'", endpoint, itemName)
			fmt.Println(item.DetailedString())
		}

	case "edit":
		itemTypeID, itemName, remArgs, err := parseItemTypeAndName(os.Args)
		if err != nil {
			log.Fatalln("ERR:", err)
		}
		if itemName == "" {
			log.Fatalln("ERR: edit requires an item ID (e.g. edit note/<id>)")
		}
		editSet.Parse(remArgs)

		switch itemTypeID {
		case types.ItemTypeNote:
			data := map[string]string{}
			if *editTitle != "" {
				data["title"] = *editTitle
			}
			if *editBody != "" {
				data["body"] = *editBody
			}
			if *editHTMLBody != "" {
				data["body_html"] = *editHTMLBody
			}
			if *editParent != "" {
				data["parent_id"] = *editParent
			}

			// Standard input handling
			bodyBytes, err := io.ReadAll(os.Stdin)
			if err != nil {
				log.Fatalln("ERR: could not read from standard input")
			}
			if len(bodyBytes) > 0 {
				data["body"] = string(bodyBytes)
			}

			if len(data) == 0 {
				log.Fatalln("ERR: nothing to edit. Use -title, -body, -body_html, -parent flags or pipe body via stdin")
			}

			dataJson, err := json.Marshal(data)
			if err != nil {
				log.Fatalln("ERR: marshaling edit data:", err)
			}

			res, err := utils.PutPath("notes/"+itemName, string(dataJson))
			err = types.CheckError(res, err)
			if err != nil {
				log.Fatalln("ERR:", err)
			}
			note := &types.Note{}
			err = json.Unmarshal([]byte(res), note)
			if err != nil {
				log.Fatalln("ERR:", err)
			}
			fmt.Println(note.DetailedString())

		default:
			data := map[string]string{}
			if *editTitle != "" {
				data["title"] = *editTitle
			}
			if *editParent != "" {
				data["parent_id"] = *editParent
			}
			if len(data) == 0 {
				log.Fatalln("ERR: nothing to edit. Use -title or -parent flags")
			}
			dataJson, err := json.Marshal(data)
			if err != nil {
				log.Fatalln("ERR: marshaling edit data:", err)
			}
			endpoint := itemTypeID.String() + "s"
			res, err := utils.PutPath(endpoint+"/"+itemName, string(dataJson))
			err = types.CheckError(res, err)
			if err != nil {
				log.Fatalln("ERR:", err)
			}
			item := &types.ItemInfo{}
			err = json.Unmarshal([]byte(res), item)
			if err != nil {
				log.Fatalln("ERR:", err)
			}
			log.Printf("Successfully edited '%s/%s'", endpoint, itemName)
			fmt.Println(item.DetailedString())
		}

	case "attach":
		if len(os.Args) < 4 {
			log.Fatalln("ERR: usage: attach tag/<tag_id> note/<note_id>")
		}
		srcType, srcID, err := parseItemSpec(os.Args[2])
		if err != nil {
			log.Fatalln("ERR:", err)
		}
		dstType, dstID, err := parseItemSpec(os.Args[3])
		if err != nil {
			log.Fatalln("ERR:", err)
		}

		if srcType == types.ItemTypeTag && dstType == types.ItemTypeNote {
			endpoint := fmt.Sprintf("tags/%s/notes", srcID)
			body := fmt.Sprintf(`{"id": "%s"}`, dstID)
			res, err := utils.PostPath(endpoint, body)
			err = types.CheckError(res, err)
			if err != nil {
				log.Fatalln("ERR:", err)
			}
			log.Printf("Successfully attached tag/%s to note/%s", srcID, dstID)
		} else {
			log.Fatalln("ERR: only 'attach tag/<id> note/<id>' is supported")
		}

	case "remove":
		if len(os.Args) < 4 {
			log.Fatalln("ERR: usage: remove tag/<tag_id> note/<note_id>")
		}
		srcType, srcID, err := parseItemSpec(os.Args[2])
		if err != nil {
			log.Fatalln("ERR:", err)
		}
		dstType, dstID, err := parseItemSpec(os.Args[3])
		if err != nil {
			log.Fatalln("ERR:", err)
		}

		if srcType == types.ItemTypeTag && dstType == types.ItemTypeNote {
			endpoint := fmt.Sprintf("tags/%s/notes/%s", srcID, dstID)
			res, err := utils.DeletePath(endpoint)
			err = types.CheckError(res, err)
			if err != nil {
				log.Fatalln("ERR:", err)
			}
			log.Printf("Successfully removed tag/%s from note/%s", srcID, dstID)
		} else {
			log.Fatalln("ERR: only 'remove tag/<id> note/<id>' is supported")
		}

	case "delete":
		itemTypeID, itemName, _, err := parseItemTypeAndName(os.Args)
		if err != nil  {
			log.Fatalln("ERR:", err)
		}
		if itemName == "" {
			log.Fatalln("ERR: must specify item id to delete")
		}
		endpoint := itemTypeID.String() + "s"
		res, err := utils.DeletePath(endpoint + "/" + itemName)
		err = types.CheckError(res, err)
		if err != nil {
			log.Fatalln("ERR:", err)
		}
		log.Println("Successfully deleted " + endpoint + "/" + itemName)

	default:
		printHelp()
		os.Exit(1)
	}

	os.Exit(0)
}

// applyQuietFlag scans args for a -q/--quiet flag. If present it silences the
// stderr log output and returns args with the flag removed so the remaining
// positional and flag parsing is unaffected. The flag may appear anywhere on
// the command line (e.g. before or after the subcommand).
func applyQuietFlag(args []string) []string {
	filtered := make([]string, 0, len(args))
	quiet := false
	for _, arg := range args {
		switch arg {
		case "-q", "-quiet", "--q", "--quiet":
			quiet = true
		default:
			filtered = append(filtered, arg)
		}
	}
	if quiet {
		log.SetOutput(io.Discard)
	}
	return filtered
}

func printHelp() {
	fmt.Println("Available Subcommands Examples:\n" +
		"   - auth\n" +
		"   - get notes/eb5e1e29c7164c4d9b9ed4a11d218cdc\n" +
		"   - create 'note/my title here' -body '# Cool heading\n\nMore'\n" +
		"   - delete note/eb5e1e29c7164c4d9b9ed4a11d218cdc\n" +
		"   - edit note/eb5e1e29c7164c4d9b9ed4a11d218cdc -title 'New Title' -body 'New body'\n" +
		"   - attach tag/35ad2b6ff4f14caf83943d00da592533 note/eb5e1e29c7164c4d9b9ed4a11d218cdc\n" +
		"   - remove tag/35ad2b6ff4f14caf83943d00da592533 note/eb5e1e29c7164c4d9b9ed4a11d218cdc\n" +
		"   - help\n" +
		"\n" +
		"Global flags:\n" +
		"   -q, --quiet   Silence log output (equivalent to 2>/dev/null)")
}

// Parses an item spec like "tag/address" or "tags" or "tag address"
func parseItemTypeAndName(args []string) (types.ItemTypeID, string, []string, error) {
	if len(args) < 3 {
		return types.ItemTypeNone, "", []string{}, fmt.Errorf("not enough arguments")
	}

	lastArg := 2
	itemTypeStr := args[2]
	itemName := ""
	if strings.Contains(itemTypeStr, "/") {
		parts := strings.Split(itemTypeStr, "/")
		itemTypeStr = parts[0]
		itemName = parts[1]
	} else if len(args) >= 4 {
		itemName = args[3]
		lastArg = 3
	}

	itemTypeID, err := types.NewItemTypeID(itemTypeStr)
	if err != nil {
		// try again without the last character which might be an 's'
		var err2 error
		itemTypeID, err2 = types.NewItemTypeID(itemTypeStr[0 : len(itemTypeStr)-1])
		if err2 != nil {
			return types.ItemTypeNone, "", []string{}, err
		}
	}

	remainingArgs := []string{}
	if len(args) > lastArg+1 {
		remainingArgs = args[lastArg+1:len(args)]
	}

	return itemTypeID, itemName, remainingArgs, nil
}

// Parses a "type/id" spec like "tag/abc123" or "note/def456"
func parseItemSpec(spec string) (types.ItemTypeID, string, error) {
	parts := strings.SplitN(spec, "/", 2)
	if len(parts) != 2 || parts[1] == "" {
		return types.ItemTypeNone, "", fmt.Errorf("expected format type/id, got '%s'", spec)
	}
	itemTypeID, err := types.NewItemTypeID(parts[0])
	if err != nil {
		// try without trailing 's'
		str := parts[0]
		itemTypeID, err = types.NewItemTypeID(str[0 : len(str)-1])
		if err != nil {
			return types.ItemTypeNone, "", fmt.Errorf("unknown item type '%s'", parts[0])
		}
	}
	return itemTypeID, parts[1], nil
}

func listNotes() (*types.Paginated[types.Note], error) {
	allItems := &types.Paginated[types.Note]{
		Items: []types.Note{},
		HasMore: false,
	}

	for page := 1; ; page++ {
		res, err := utils.GetPath(utils.AppendQueryStringToPath("notes", "page", page))
		err = types.CheckError(res, err)
		if err != nil {
			return nil, err
		}

		items, err := types.NewPaginated[types.Note](res)
		if err != nil {
			return nil, err
		}

		allItems.Items = append(allItems.Items, items.Items...)

		if !items.HasMore {
			break
		}
	}

	return allItems, nil
}

// For non-note item types, we can query them by title using search
func queryItemType(itemTypeID types.ItemTypeID,
	itemName string) (*types.Paginated[types.ItemInfo], error) {

	if itemName == "" {
		itemName = "*"
	}
	allItems := &types.Paginated[types.ItemInfo]{
		Items: []types.ItemInfo{},
		HasMore: false,
	}

	for page := 1; ; page++ {
		query := utils.AppendQueryStringsToPath("search", map[string]any{
			"query": itemName,
			"type": itemTypeID.String(),
			"page": page,
		})
		log.Println("Query:", query)
		res, err := utils.GetPath(query)
		err = types.CheckError(res, err)
		if err != nil {
			return nil, err
		}

		items, err := types.NewPaginated[types.ItemInfo](res)
		if err != nil {
			return nil, err
		}

		allItems.Items = append(allItems.Items, items.Items...)

		if !items.HasMore {
			break
		}
	}

	return allItems, nil
}

