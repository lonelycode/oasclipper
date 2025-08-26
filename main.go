// oasclipper: OpenAPI/Swagger CLI utility
package main

import (
	"flag"
	"fmt"
	"io/ioutil"
	"os"
	"strings"

	"github.com/pb33f/libopenapi"
	base "github.com/pb33f/libopenapi/datamodel/high/base"
	v2 "github.com/pb33f/libopenapi/datamodel/high/v2"
	v3 "github.com/pb33f/libopenapi/datamodel/high/v3"
	"github.com/pb33f/libopenapi/orderedmap"
	"gopkg.in/yaml.v3"
)

func usage() {
	fmt.Println(`oasclipper - OpenAPI/Swagger CLI utility

Usage:
  oasclipper list --spec=<file>
      List all available operations in the spec.

  oasclipper search --spec=<file> --keyword=<kw>
      Search operation descriptions for a keyword.

  oasclipper prune --spec=<file> --operations=<op1,op2> --output=<file>
      Prune the OAS spec to only include the given operations and their dependencies.
`)
}

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(1)
	}

	cmd := os.Args[1]
	switch cmd {
	case "list":
		listCmd := flag.NewFlagSet("list", flag.ExitOnError)
		specFile := listCmd.String("spec", "", "Path to OAS spec file (YAML or JSON)")
		listCmd.Parse(os.Args[2:])
		if *specFile == "" {
			fmt.Println("Missing --spec argument")
			os.Exit(1)
		}
		if err := listOperations(*specFile); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
	case "search":
		searchCmd := flag.NewFlagSet("search", flag.ExitOnError)
		specFile := searchCmd.String("spec", "", "Path to OAS spec file (YAML or JSON)")
		keyword := searchCmd.String("keyword", "", "Keyword to search in operation descriptions")
		searchCmd.Parse(os.Args[2:])
		if *specFile == "" || *keyword == "" {
			fmt.Println("Missing --spec or --keyword argument")
			os.Exit(1)
		}
		if err := searchOperations(*specFile, *keyword); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
	case "prune":
		pruneCmd := flag.NewFlagSet("prune", flag.ExitOnError)
		specFile := pruneCmd.String("spec", "", "Path to OAS spec file (YAML or JSON)")
		ops := pruneCmd.String("operations", "", "Comma-separated list of operationIds to keep")
		output := pruneCmd.String("output", "", "Output file for pruned spec")
		pruneCmd.Parse(os.Args[2:])
		if *specFile == "" || *ops == "" || *output == "" {
			fmt.Println("Missing --spec, --operations, or --output argument")
			os.Exit(1)
		}
		if err := pruneSpec(*specFile, *ops, *output); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
	default:
		usage()
		os.Exit(1)
	}
}

func listOperations(specFile string) error {
	data, err := ioutil.ReadFile(specFile)
	if err != nil {
		return fmt.Errorf("failed to read spec file: %w", err)
	}

	doc, err := libopenapi.NewDocument(data)
	if err != nil {
		return fmt.Errorf("failed to parse spec: %w", err)
	}

	// Try v3 first
	if v3Model, v3Errs := doc.BuildV3Model(); len(v3Errs) == 0 && v3Model != nil {
		fmt.Println("Detected OpenAPI v3.x spec")
		for pair := v3Model.Model.Paths.PathItems.First(); pair != nil; pair = pair.Next() {
			path := pair.Key()
			pathItem := pair.Value()
			for method, op := range getV3Ops(pathItem) {
				if op == nil {
					continue
				}
				fmt.Printf("%-7s %s\n", strings.ToUpper(method), path)
				fmt.Printf("  operationId: %s\n", op.OperationId)
				if op.Summary != "" {
					fmt.Printf("  summary: %s\n", op.Summary)
				}
				if op.Description != "" {
					fmt.Printf("  description: %s\n", op.Description)
				}
			}
		}
		return nil
	}

	// Try v2 (Swagger)
	if v2Model, v2Errs := doc.BuildV2Model(); len(v2Errs) == 0 && v2Model != nil {
		fmt.Println("Detected OpenAPI v2 (Swagger) spec")
		for pair := v2Model.Model.Paths.PathItems.First(); pair != nil; pair = pair.Next() {
			path := pair.Key()
			pathItem := pair.Value()
			for method, op := range getV2Ops(pathItem) {
				if op == nil {
					continue
				}
				fmt.Printf("%-7s %s\n", strings.ToUpper(method), path)
				fmt.Printf("  operationId: %s\n", op.OperationId)
				if op.Summary != "" {
					fmt.Printf("  summary: %s\n", op.Summary)
				}
				if op.Description != "" {
					fmt.Printf("  description: %s\n", op.Description)
				}
			}
		}
		return nil
	}

	return fmt.Errorf("could not detect OpenAPI version or failed to parse spec")
}

// getV3Ops returns a map of method -> operation for a v3 PathItem
func getV3Ops(item *v3.PathItem) map[string]*v3.Operation {
	return map[string]*v3.Operation{
		"get":     item.Get,
		"put":     item.Put,
		"post":    item.Post,
		"delete":  item.Delete,
		"options": item.Options,
		"head":    item.Head,
		"patch":   item.Patch,
		"trace":   item.Trace,
	}
}

// getV2Ops returns a map of method -> operation for a v2 PathItem
func getV2Ops(item *v2.PathItem) map[string]*v2.Operation {
	return map[string]*v2.Operation{
		"get":     item.Get,
		"put":     item.Put,
		"post":    item.Post,
		"delete":  item.Delete,
		"options": item.Options,
		"head":    item.Head,
		"patch":   item.Patch,
	}
}

func searchOperations(specFile, keyword string) error {
	data, err := ioutil.ReadFile(specFile)
	if err != nil {
		return fmt.Errorf("failed to read spec file: %w", err)
	}
	kw := strings.ToLower(keyword)

	doc, err := libopenapi.NewDocument(data)
	if err != nil {
		return fmt.Errorf("failed to parse spec: %w", err)
	}

	found := false

	// Try v3 first
	if v3Model, v3Errs := doc.BuildV3Model(); len(v3Errs) == 0 && v3Model != nil {
		for pair := v3Model.Model.Paths.PathItems.First(); pair != nil; pair = pair.Next() {
			path := pair.Key()
			pathItem := pair.Value()
			for method, op := range getV3Ops(pathItem) {
				if op == nil {
					continue
				}
				summary := strings.ToLower(op.Summary)
				description := strings.ToLower(op.Description)
				if strings.Contains(summary, kw) || strings.Contains(description, kw) {
					found = true
					fmt.Printf("%-7s %s\n", strings.ToUpper(method), path)
					fmt.Printf("  operationId: %s\n", op.OperationId)
					if op.Summary != "" {
						fmt.Printf("  summary: %s\n", op.Summary)
					}
					if op.Description != "" {
						fmt.Printf("  description: %s\n", op.Description)
					}
				}
			}
		}
		if !found {
			fmt.Println("No operations found matching keyword.")
		}
		return nil
	}

	// Try v2 (Swagger)
	if v2Model, v2Errs := doc.BuildV2Model(); len(v2Errs) == 0 && v2Model != nil {
		for pair := v2Model.Model.Paths.PathItems.First(); pair != nil; pair = pair.Next() {
			path := pair.Key()
			pathItem := pair.Value()
			for method, op := range getV2Ops(pathItem) {
				if op == nil {
					continue
				}
				summary := strings.ToLower(op.Summary)
				description := strings.ToLower(op.Description)
				if strings.Contains(summary, kw) || strings.Contains(description, kw) {
					found = true
					fmt.Printf("%-7s %s\n", strings.ToUpper(method), path)
					fmt.Printf("  operationId: %s\n", op.OperationId)
					if op.Summary != "" {
						fmt.Printf("  summary: %s\n", op.Summary)
					}
					if op.Description != "" {
						fmt.Printf("  description: %s\n", op.Description)
					}
				}
			}
		}
		if !found {
			fmt.Println("No operations found matching keyword.")
		}
		return nil
	}

	return fmt.Errorf("could not detect OpenAPI version or failed to parse spec")
}

// preprocessRefs normalizes all $ref values in the spec by stripping namespace prefixes.
func preprocessRefs(data []byte) ([]byte, error) {
	var root yaml.Node
	if err := yaml.Unmarshal(data, &root); err != nil {
		return nil, fmt.Errorf("failed to parse YAML: %w", err)
	}
	var walk func(node *yaml.Node)
	walk = func(node *yaml.Node) {
		if node == nil {
			return
		}
		if node.Kind == yaml.MappingNode {
			for i := 0; i < len(node.Content)-1; i += 2 {
				key := node.Content[i]
				val := node.Content[i+1]
				if key.Value == "$ref" && val.Kind == yaml.ScalarNode {
					ref := val.Value
					if strings.HasPrefix(ref, "#/components/") {
						parts := strings.Split(ref, "/")
						if len(parts) == 4 {
							name := parts[3]
							if idx := strings.LastIndexAny(name, "._"); idx != -1 {
								// Always strip prefix for normalization
								name = name[idx+1:]
								parts[3] = name
								val.Value = strings.Join(parts, "/")
							}
						}
					}
				} else {
					walk(val)
				}
			}
		} else if node.Kind == yaml.SequenceNode {
			for _, n := range node.Content {
				walk(n)
			}
		}
	}
	walk(&root)
	out, err := yaml.Marshal(&root)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal YAML: %w", err)
	}
	return out, nil
}

func pruneSpec(specFile, ops, output string) error {
	data, err := ioutil.ReadFile(specFile)
	if err != nil {
		return fmt.Errorf("failed to read spec file: %w", err)
	}

	// Preprocess all $ref values to normalize namespacing
	data, err = preprocessRefs(data)
	if err != nil {
		return fmt.Errorf("failed to preprocess $ref values: %w", err)
	}

	doc, err := libopenapi.NewDocument(data)
	if err != nil {
		return fmt.Errorf("failed to parse spec: %w", err)
	}

	// Parse operationIds to keep
	opSet := make(map[string]struct{})
	for _, op := range strings.Split(ops, ",") {
		opSet[strings.TrimSpace(op)] = struct{}{}
	}

	// Try v3 first (pruning only supported for v3)
	if v3Model, v3Errs := doc.BuildV3Model(); len(v3Errs) == 0 && v3Model != nil {
		pathsToRemove := []string{}
		// First pass: Remove operations not in opSet
		for pair := v3Model.Model.Paths.PathItems.First(); pair != nil; pair = pair.Next() {
			path := pair.Key()
			pathItem := pair.Value()
			// Track which methods to remove from this path
			removeMethods := []string{}
			for method, op := range getV3Ops(pathItem) {
				if op == nil {
					continue
				}
				if _, keep := opSet[op.OperationId]; !keep {
					removeMethods = append(removeMethods, method)
				}
			}
			// Remove unwanted methods
			for _, method := range removeMethods {
				switch method {
				case "get":
					pathItem.Get = nil
				case "put":
					pathItem.Put = nil
				case "post":
					pathItem.Post = nil
				case "delete":
					pathItem.Delete = nil
				case "options":
					pathItem.Options = nil
				case "head":
					pathItem.Head = nil
				case "patch":
					pathItem.Patch = nil
				case "trace":
					pathItem.Trace = nil
				}
			}
			// If all operations are removed, mark path for removal
			allNil := true
			for _, op := range getV3Ops(pathItem) {
				if op != nil {
					allNil = false
					break
				}
			}
			if allNil {
				pathsToRemove = append(pathsToRemove, path)
			}
		}
		// Remove empty paths
		for _, path := range pathsToRemove {
			v3Model.Model.Paths.PathItems.Delete(path)
		}

		// Prune unused components (schemas, parameters, etc.)
		if v3Model.Model.Components != nil {
			// --- Enhanced recursive dependency tracking ---
			type refType string
			const (
				refSchema         refType = "schemas"
				refResponse       refType = "responses"
				refParameter      refType = "parameters"
				refRequestBody    refType = "requestBodies"
				refHeader         refType = "headers"
				refSecurityScheme refType = "securitySchemes"
				refExample        refType = "examples"
				refLink           refType = "links"
			)
			type refKey struct {
				typ  refType
				name string
			}
			// All referenced components (transitive closure)
			needed := make(map[refKey]struct{})
			// Work queue for BFS
			queue := []refKey{}

			// Helper to enqueue a reference (records both original and normalized names)
			enqueue := func(typ refType, name string) {
				k := refKey{typ, name}
				if _, ok := needed[k]; !ok {
					needed[k] = struct{}{}
					queue = append(queue, k)
				}
				// Also enqueue normalized name if different
				if idx := strings.LastIndexAny(name, "._"); idx != -1 {
					norm := name[idx+1:]
					if norm != name {
						k2 := refKey{typ, norm}
						if _, ok := needed[k2]; !ok {
							needed[k2] = struct{}{}
							queue = append(queue, k2)
						}
					}
				}
			}

			// Helper to parse $ref and enqueue, with both original and normalized names
			collectRef := func(ref string) {
				if strings.HasPrefix(ref, "#/components/") {
					parts := strings.Split(ref, "/")
					if len(parts) == 4 {
						name := parts[3]
						switch parts[2] {
						case "schemas":
							enqueue(refSchema, name)
						case "responses":
							enqueue(refResponse, name)
						case "parameters":
							enqueue(refParameter, name)
						case "requestBodies":
							enqueue(refRequestBody, name)
						case "headers":
							enqueue(refHeader, name)
						case "securitySchemes":
							enqueue(refSecurityScheme, name)
						case "examples":
							enqueue(refExample, name)
						case "links":
							enqueue(refLink, name)
						}
					}
				}
			}

			// Recursively collect all $ref dependencies from a schema proxy
			var collectSchemaRefs func(schema *base.SchemaProxy)
			collectSchemaRefs = func(schema *base.SchemaProxy) {
				if schema == nil {
					return
				}
				if schema.IsReference() {
					collectRef(schema.GetReference())
					return
				}
				s := schema.Schema()
				if s == nil {
					return
				}
				// Properties
				if s.Properties != nil {
					for pair := s.Properties.First(); pair != nil; pair = pair.Next() {
						collectSchemaRefs(pair.Value())
					}
				}
				// Items
				if s.Items != nil && s.Items.A != nil {
					collectSchemaRefs(s.Items.A)
				}
				// AdditionalProperties
				if s.AdditionalProperties != nil && s.AdditionalProperties.A != nil {
					collectSchemaRefs(s.AdditionalProperties.A)
				}
				// AllOf, AnyOf, OneOf, Not
				for _, sub := range s.AllOf {
					collectSchemaRefs(sub)
				}
				for _, sub := range s.AnyOf {
					collectSchemaRefs(sub)
				}
				for _, sub := range s.OneOf {
					collectSchemaRefs(sub)
				}
				if s.Not != nil {
					collectSchemaRefs(s.Not)
				}
			}

			// Collect all refs from a parameter (handles both inline and reference)
			collectParameterRefs := func(param *v3.Parameter) {
				if param == nil {
					return
				}
				if param.GoLow().IsReference() {
					collectRef(param.GoLow().Reference.GetReference())
					return
				}
				if param.Schema != nil {
					collectSchemaRefs(param.Schema)
				}
				if param.Content != nil {
					for pair := param.Content.First(); pair != nil; pair = pair.Next() {
						mt := pair.Value()
						if mt != nil && mt.Schema != nil {
							collectSchemaRefs(mt.Schema)
						}
					}
				}
			}

			// Collect all refs from a response (including headers, links, etc.)
			collectResponseRefs := func(resp *v3.Response) {
				if resp == nil {
					return
				}
				// If the response itself is a $ref, collect it
				if resp.GoLow().IsReference() {
					collectRef(resp.GoLow().Reference.GetReference())
					return
				}
				// Content schemas
				if resp.Content != nil {
					for pair := resp.Content.First(); pair != nil; pair = pair.Next() {
						mt := pair.Value()
						if mt != nil && mt.Schema != nil {
							collectSchemaRefs(mt.Schema)
						}
					}
				}
				// Headers
				if resp.Headers != nil {
					for pair := resp.Headers.First(); pair != nil; pair = pair.Next() {
						// TODO: If headers can be references, handle here
					}
				}
				// Links
				if resp.Links != nil {
					for pair := resp.Links.First(); pair != nil; pair = pair.Next() {
						// TODO: If links can be references, handle here
					}
				}
			}

			// Collect all refs from a request body
			collectRequestBodyRefs := func(rb *v3.RequestBody) {
				if rb == nil {
					return
				}
				if rb.Content != nil {
					for pair := rb.Content.First(); pair != nil; pair = pair.Next() {
						mt := pair.Value()
						if mt != nil && mt.Schema != nil {
							collectSchemaRefs(mt.Schema)
						}
					}
				}
			}

			// Collect all refs from an operation
			collectOperationRefs := func(op *v3.Operation) {
				if op == nil {
					return
				}
				// Parameters
				for _, param := range op.Parameters {
					collectParameterRefs(param)
				}
				// RequestBody
				collectRequestBodyRefs(op.RequestBody)
				// Responses
				if op.Responses != nil {
					for pair := op.Responses.Codes.First(); pair != nil; pair = pair.Next() {
						collectResponseRefs(pair.Value())
					}
				}
				// Callbacks (not handled here for brevity)
			}

			// Collect all refs from all remaining operations and path item parameters
			for pair := v3Model.Model.Paths.PathItems.First(); pair != nil; pair = pair.Next() {
				pathItem := pair.Value()
				// Path item parameters
				if pathItem.Parameters != nil {
					for _, param := range pathItem.Parameters {
						collectParameterRefs(param)
					}
				}
				// Operation parameters
				for _, op := range getV3Ops(pathItem) {
					collectOperationRefs(op)
				}
			}

			// --- BFS to collect all transitive dependencies ---
			for i := 0; i < len(queue); i++ {
				ref := queue[i]
				switch ref.typ {
				case refSchema:
					if v3Model.Model.Components.Schemas != nil {
						schema := v3Model.Model.Components.Schemas.GetOrZero(ref.name)
						collectSchemaRefs(schema)
					}
				case refResponse:
					if v3Model.Model.Components.Responses != nil {
						resp := v3Model.Model.Components.Responses.GetOrZero(ref.name)
						collectResponseRefs(resp)
					}
				case refParameter:
					if v3Model.Model.Components.Parameters != nil {
						param := v3Model.Model.Components.Parameters.GetOrZero(ref.name)
						collectParameterRefs(param)
					}
				case refRequestBody:
					if v3Model.Model.Components.RequestBodies != nil {
						rb := v3Model.Model.Components.RequestBodies.GetOrZero(ref.name)
						collectRequestBodyRefs(rb)
					}
					// TODO: Add similar logic for headers, securitySchemes, examples, links if needed
				}
			}

			// Debug: Print all needed response keys and available response keys before pruning
			if v3Model.Model.Components.Responses != nil {
				fmt.Println("DEBUG: Needed response keys before pruning:")
				for k := range needed {
					if k.typ == refResponse {
						fmt.Printf("  needed: %s\n", k.name)
					}
				}
				fmt.Println("DEBUG: Available response keys before pruning:")
				for pair := v3Model.Model.Components.Responses.First(); pair != nil; pair = pair.Next() {
					fmt.Printf("  available: %s\n", pair.Key())
				}
			}

			// Prune components not in needed set (keep if original or normalized name is needed)
			pruneMap := func(m interface{}, typ refType) {
				switch mm := m.(type) {
				case *orderedmap.Map[string, *base.SchemaProxy]:
					for pair := mm.First(); pair != nil; pair = pair.Next() {
						name := pair.Key()
						keep := false
						if _, ok := needed[refKey{refSchema, name}]; ok {
							keep = true
						} else if idx := strings.LastIndexAny(name, "._"); idx != -1 {
							norm := name[idx+1:]
							if _, ok2 := needed[refKey{refSchema, norm}]; ok2 {
								keep = true
							}
						}
						if !keep {
							mm.Delete(name)
						}
					}
				case *orderedmap.Map[string, *v3.Response]:
					for pair := mm.First(); pair != nil; pair = pair.Next() {
						name := pair.Key()
						keep := false
						if _, ok := needed[refKey{refResponse, name}]; ok {
							keep = true
						} else if idx := strings.LastIndexAny(name, "._"); idx != -1 {
							norm := name[idx+1:]
							if _, ok2 := needed[refKey{refResponse, norm}]; ok2 {
								keep = true
							}
						}
						if !keep {
							mm.Delete(name)
						}
					}
				case *orderedmap.Map[string, *v3.Parameter]:
					for pair := mm.First(); pair != nil; pair = pair.Next() {
						name := pair.Key()
						keep := false
						if _, ok := needed[refKey{refParameter, name}]; ok {
							keep = true
						} else if idx := strings.LastIndexAny(name, "._"); idx != -1 {
							norm := name[idx+1:]
							if _, ok2 := needed[refKey{refParameter, norm}]; ok2 {
								keep = true
							}
						}
						if !keep {
							mm.Delete(name)
						}
					}
				case *orderedmap.Map[string, *v3.RequestBody]:
					for pair := mm.First(); pair != nil; pair = pair.Next() {
						name := pair.Key()
						keep := false
						if _, ok := needed[refKey{refRequestBody, name}]; ok {
							keep = true
						} else if idx := strings.LastIndexAny(name, "._"); idx != -1 {
							norm := name[idx+1:]
							if _, ok2 := needed[refKey{refRequestBody, norm}]; ok2 {
								keep = true
							}
						}
						if !keep {
							mm.Delete(name)
						}
					}
					// TODO: Add similar logic for headers, securitySchemes, examples, links if needed
				}
			}
			if v3Model.Model.Components.Schemas != nil {
				pruneMap(v3Model.Model.Components.Schemas, refSchema)
			}
			if v3Model.Model.Components.Responses != nil {
				pruneMap(v3Model.Model.Components.Responses, refResponse)
			}
			if v3Model.Model.Components.Parameters != nil {
				pruneMap(v3Model.Model.Components.Parameters, refParameter)
			}
			if v3Model.Model.Components.RequestBodies != nil {
				pruneMap(v3Model.Model.Components.RequestBodies, refRequestBody)
			}
			// TODO: Prune headers, securitySchemes, examples, links if needed
		}

		// Render and reload the pruned model
		_, _, newModel, errs := doc.RenderAndReload()
		if len(errs) > 0 {
			return fmt.Errorf("failed to re-render pruned spec: %v", errs)
		}

		// Render the new model to YAML
		rendered, err := newModel.Model.Render()
		if err != nil {
			return fmt.Errorf("failed to render pruned spec: %w", err)
		}

		// Write to output file
		if err := ioutil.WriteFile(output, rendered, 0644); err != nil {
			return fmt.Errorf("failed to write pruned spec: %w", err)
		}

		fmt.Printf("Pruned spec written to %s\n", output)
		return nil
	}

	// Try v2 (Swagger) - not supported
	if v2Model, v2Errs := doc.BuildV2Model(); len(v2Errs) == 0 && v2Model != nil {
		return fmt.Errorf("pruning is only supported for OpenAPI v3.x specs")
	}

	return fmt.Errorf("could not detect OpenAPI version or failed to parse spec")
}
